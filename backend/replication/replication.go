package replication

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/patel-mann/notflix/backend/db"
	notflixrpc "github.com/patel-mann/notflix/backend/rpc"
	"gorm.io/gorm"
)

type OperationType string

const (
	OpInsert OperationType = "INSERT"
	OpUpdate OperationType = "UPDATE"
	OpDelete OperationType = "DELETE"
)

type ReplicationOp struct {
	ID        int64         `json:"id"`
	Type      OperationType `json:"type"`
	Table     string        `json:"table"`
	Data      string        `json:"data"`
	CreatedAt time.Time     `json:"created_at"`
	Attempts  int           `json:"attempts"`
}

type ReplicationMessage struct {
	Type       string        `json:"type"`
	LogID      int64         `json:"log_id"`
	LeaderTerm int64         `json:"leader_term"`
	Operation  OperationType `json:"operation"`
	Table      string        `json:"table"`
	Data       string        `json:"data"`
	Timestamp  time.Time     `json:"timestamp"`
}

type electionInfo interface {
	GetLeader() (string, string)
	GetAddress() string
	GetClusterNodes() []string
	IsCurrentLeader() bool
	GetCurrentTerm() int64
	AdoptTermIfHigher(t int64)
}

type ReplicationService struct {
	mu                 sync.RWMutex
	nodeID             string
	address            string
	rpcAddress         string
	clusterNodes       []string
	rpcNodes           []string
	followerAddrs      []string
	outbox             []ReplicationOp
	circuitBreaker     *CircuitBreaker
	httpClient         *http.Client
	replicating        bool
	lastHeartbeat      time.Time
	election           electionInfo
	lastQuorumAcks     int
	lastQuorumRequired int
}

var (
	replicationInstance *ReplicationService
	replicationOnce     sync.Once
)

func GetReplicationService() *ReplicationService {
	return replicationInstance
}

func NewReplicationService(electionService electionInfo) (*ReplicationService, error) {
	var err error
	replicationOnce.Do(func() {
		address := getEnv("NODE_ADDR", "127.0.0.1:8080")
		rpcAddress := getEnv("RPC_PORT", ":8080")
		if !strings.HasPrefix(rpcAddress, ":") {
			rpcAddress = ":" + rpcAddress
		}
		rpcAddress = strings.TrimPrefix(address, ":127.0.0.1:") + strings.TrimPrefix(rpcAddress, ":")
		rpcAddress = "127.0.0.1:" + rpcAddress

		clusterNodes := parseNodes(getEnv("CLUSTER_NODES", ""))
		rpcNodes := parseNodes(getEnv("RPC_NODES", ""))

		var followerAddrs []string
		for _, node := range clusterNodes {
			if node != address {
				followerAddrs = append(followerAddrs, node)
			}
		}

		replicationInstance = &ReplicationService{
			nodeID:         getEnv("NODE_ID", "node-1"),
			address:        address,
			rpcAddress:     rpcAddress,
			clusterNodes:   clusterNodes,
			rpcNodes:       rpcNodes,
			followerAddrs:  followerAddrs,
			outbox:         []ReplicationOp{},
			circuitBreaker: NewCircuitBreaker(15*time.Second, 3),
			httpClient: &http.Client{
				Timeout: 15 * time.Second,
			},
			election: electionService,
		}

		for _, addr := range followerAddrs {
			replicationInstance.circuitBreaker.RegisterFollower("", addr)
		}

		go replicationInstance.syncWorker()

		err = nil
	})

	if err != nil {
		return nil, err
	}
	return replicationInstance, nil
}

func parseNodes(nodes string) []string {
	var result []string
	for _, n := range strings.Split(nodes, ",") {
		if trimmed := strings.TrimSpace(n); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// ReplicateWithQuorum performs synchronous quorum replication.
// Writes to the leader's replication log (gives us log_id).
// Fans out RPC calls to all followers in parallel.
// Waits for a majority of the cluster to ACK (leader counts as 1).
// Returns nil only if quorum is met; returns ErrReplicationQuorum otherwise.
func (r *ReplicationService) ReplicateWithQuorum(opType OperationType, table string, data interface{}) error {
	return r.replicateWithQuorumUsingDB(db.DB, opType, table, data, false)
}

// ReplicateWithQuorumTx is the transaction-safe variant used when the caller is
// already inside a DB transaction. It ensures the replication log insert (and
// cluster_state update) happen on the same SQLite connection, avoiding SQLITE_BUSY.
//
// The caller is responsible for committing/rolling back the transaction.
func (r *ReplicationService) ReplicateWithQuorumTx(tx *gorm.DB, opType OperationType, table string, data interface{}) error {
	return r.replicateWithQuorumUsingDB(tx, opType, table, data, true)
}

func (r *ReplicationService) replicateWithQuorumUsingDB(writeDB *gorm.DB, opType OperationType, table string, data interface{}, txMode bool) error {
	if r.election == nil || !r.election.IsCurrentLeader() {
		return nil
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("[%s] Failed to marshal replication data: %v", r.nodeID, err)
		return err
	}

	// Step 1: Write to leader's own replication log
	entry := db.ReplicationLogEntry{
		OpType:      string(opType),
		EntityTable: table,
		Payload:     string(dataBytes),
	}
	if writeDB == nil {
		writeDB = db.DB
	}
	if err := writeDB.Create(&entry).Error; err != nil {
		log.Printf("[%s] quorum: replication log insert failed: %v", r.nodeID, err)
		return err
	}
	if err := setLastAppliedLogIDWith(writeDB, entry.ID); err != nil {
		log.Printf("[%s] quorum: setLastApplied failed: %v", r.nodeID, err)
	}

	leaderTerm := r.election.GetCurrentTerm()

	// Step 2: Determine quorum requirement
	r.mu.RLock()
	followerAddrs := make([]string, len(r.followerAddrs))
	copy(followerAddrs, r.followerAddrs)
	r.mu.RUnlock()

	clusterSize := 1 + len(followerAddrs) // leader + followers
	quorumNeeded := clusterSize/2 + 1     // majority
	acks := 1                             // leader already wrote — counts as 1 ACK

	log.Printf("[%s] [LEADER] PASSIVE-REPL: wrote log_id=%d %s on %s — broadcasting to followers (cluster=%d, quorum=%d)",
		r.nodeID, entry.ID, opType, table, clusterSize, quorumNeeded)

	if len(followerAddrs) == 0 || acks >= quorumNeeded {
		// Single-node cluster: quorum trivially met
		r.mu.Lock()
		r.lastQuorumAcks = acks
		r.lastQuorumRequired = quorumNeeded
		r.mu.Unlock()
		return nil
	}

	// Step 3: Fan out RPCs to followers in parallel, collect ACKs
	type ackResult struct {
		addr string
		ok   bool
	}

	ackCh := make(chan ackResult, len(followerAddrs))

	for _, addr := range followerAddrs {
		go func(address string) {
			ok := r.sendReplicationSync(address, opType, table, string(dataBytes), entry.ID, leaderTerm)
			if ok {
				r.circuitBreaker.RecordSuccess(address)
			} else {
				r.circuitBreaker.RecordFailure(address)
			}
			ackCh <- ackResult{addr: address, ok: ok}
		}(addr)
	}

	// Step 4: Wait for quorum or timeout
	timeout := time.After(5 * time.Second)
	received := 0
	for received < len(followerAddrs) {
		select {
		case res := <-ackCh:
			received++
			if res.ok {
				acks++
				log.Printf("[%s] [LEADER] PASSIVE-REPL: ACK from follower %s (acks=%d/%d)", r.nodeID, res.addr, acks, quorumNeeded)
			} else {
				log.Printf("[%s] [LEADER] PASSIVE-REPL: NACK from follower %s (acks=%d/%d)", r.nodeID, res.addr, acks, quorumNeeded)
			}
			if acks >= quorumNeeded {
				// Quorum met — drain remaining in background
				go func() {
					for received < len(followerAddrs) {
						<-ackCh
						received++
					}
				}()
				r.mu.Lock()
				r.lastQuorumAcks = acks
				r.lastQuorumRequired = quorumNeeded
				r.mu.Unlock()
				log.Printf("[%s] [LEADER] PASSIVE-REPL: quorum MET for log_id=%d (%d/%d) — write committed", r.nodeID, entry.ID, acks, quorumNeeded)
				return nil
			}
		case <-timeout:
			r.mu.Lock()
			r.lastQuorumAcks = acks
			r.lastQuorumRequired = quorumNeeded
			r.mu.Unlock()
			log.Printf("[%s] [LEADER] PASSIVE-REPL: quorum TIMEOUT for log_id=%d (%d/%d) — rolling back", r.nodeID, entry.ID, acks, quorumNeeded)
			// In txMode, the caller should rollback the transaction, which will also
			// rollback the replication_log insert and cluster_state update.
			if !txMode {
				// Rollback: remove from leader's log
				deleteReplicationLogEntry(entry.ID)
			}
			return ErrReplicationQuorum
		}
	}

	// All responses received but quorum never met
	r.mu.Lock()
	r.lastQuorumAcks = acks
	r.lastQuorumRequired = quorumNeeded
	r.mu.Unlock()

	if acks >= quorumNeeded {
		log.Printf("[%s] [LEADER] PASSIVE-REPL: quorum MET for log_id=%d (%d/%d) — write committed", r.nodeID, entry.ID, acks, quorumNeeded)
		return nil
	}

	log.Printf("[%s] [LEADER] PASSIVE-REPL: quorum FAILED for log_id=%d (%d/%d) — rolling back", r.nodeID, entry.ID, acks, quorumNeeded)
	if !txMode {
		deleteReplicationLogEntry(entry.ID)
	}
	return ErrReplicationQuorum
}

// syncWorker processes the outbox sequentially, one operation at a time.
// This prevents SQLITE_BUSY by ensuring only one goroutine writes to the DB.
func (r *ReplicationService) syncWorker() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		if len(r.outbox) == 0 {
			r.mu.Unlock()
			continue
		}

		op := r.outbox[0]
		leaderTerm := int64(0)
		if r.election != nil {
			leaderTerm = r.election.GetCurrentTerm()
		}
		r.mu.Unlock()

		entry := db.ReplicationLogEntry{
			OpType:      string(op.Type),
			EntityTable: op.Table,
			Payload:     op.Data,
		}
		if err := db.DB.Create(&entry).Error; err != nil {
			log.Printf("[%s] sync: replication log insert failed: %v (retrying...)", r.nodeID, err)
			time.Sleep(100 * time.Millisecond)
			continue
		}

		if err := setLastAppliedLogID(entry.ID); err != nil {
			log.Printf("[%s] sync: setLastApplied failed: %v", r.nodeID, err)
		}

		go r.sendToFollowers(op.Type, op.Table, op.Data, entry.ID, leaderTerm)

		log.Printf("[%s] [LEADER] PASSIVE-REPL: synced %s on %s log_id=%d — sent to followers", r.nodeID, op.Type, op.Table, entry.ID)

		r.mu.Lock()
		if len(r.outbox) > 0 {
			r.outbox = r.outbox[1:]
		}
		r.mu.Unlock()
	}
}
//
// func (r *ReplicationService) ReplicateAsync(opType OperationType, table string, data interface{}) {
// 	if r.election == nil || !r.election.IsCurrentLeader() {
// 		return
// 	}
//
// 	dataBytes, err := json.Marshal(data)
// 	if err != nil {
// 		log.Printf("[%s] Failed to marshal replication data: %v", r.nodeID, err)
// 		return
// 	}
//
// 	entry := db.ReplicationLogEntry{
// 		OpType:      string(opType),
// 		EntityTable: table,
// 		Payload:     string(dataBytes),
// 	}
// 	if err := db.DB.Create(&entry).Error; err != nil {
// 		log.Printf("[%s] replication log insert failed: %v", r.nodeID, err)
// 		return
// 	}
// 	if err := setLastAppliedLogID(entry.ID); err != nil {
// 		log.Printf("[%s] leader setLastApplied: %v", r.nodeID, err)
// 	}
//
// 	op := ReplicationOp{
// 		ID:        entry.ID,
// 		Type:      opType,
// 		Table:     table,
// 		Data:      string(dataBytes),
// 		CreatedAt: time.Now(),
// 		Attempts:  0,
// 	}
//
// 	r.mu.Lock()
// 	r.outbox = append(r.outbox, op)
// 	r.mu.Unlock()
//
// 	log.Printf("[%s] [LEADER] PASSIVE-REPL: queued %s on %s log_id=%d for broadcast", r.nodeID, opType, table, entry.ID)
// 	leaderTerm := r.election.GetCurrentTerm()
// 	go r.sendToFollowers(opType, table, string(dataBytes), entry.ID, leaderTerm)
// }

func (r *ReplicationService) sendToFollowers(opType OperationType, table, data string, logID int64, leaderTerm int64) {
	r.mu.RLock()
	followerAddrs := make([]string, len(r.followerAddrs))
	copy(followerAddrs, r.followerAddrs)
	r.mu.RUnlock()

	msg := ReplicationMessage{
		Type:       "REPLICATE",
		LogID:      logID,
		LeaderTerm: leaderTerm,
		Operation:  opType,
		Table:      table,
		Data:       data,
		Timestamp:  time.Now(),
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for _, addr := range followerAddrs {
		if !r.circuitBreaker.IsAvailable(addr) {
			continue
		}

		go func(address string) {
			err := r.sendReplication(address, body)
			if err != nil {
				r.circuitBreaker.RecordFailure(address)
			} else {
				r.circuitBreaker.RecordSuccess(address)
			}
		}(addr)
	}
}

func (r *ReplicationService) sendReplication(addr string, body []byte) error {
	var msg ReplicationMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return err
	}
	return r.sendReplicationRPC(addr, &msg)
}

func (r *ReplicationService) HandleReplication(w http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var msg ReplicationMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		http.Error(w, "Invalid message", http.StatusBadRequest)
		return
	}

	switch msg.Type {
	case "REPLICATE":
		if r.election != nil && r.election.IsCurrentLeader() {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.election != nil && msg.LeaderTerm > 0 {
			r.election.AdoptTermIfHigher(msg.LeaderTerm)
		}
		if r.election != nil && msg.LeaderTerm > 0 && msg.LeaderTerm < r.election.GetCurrentTerm() {
			http.Error(w, "stale term", http.StatusConflict)
			return
		}
		last := getLastAppliedLogID()
		if msg.LogID <= last {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "duplicate": true})
			return
		}
		if msg.LogID > last+1 {
			for i := 0; i < 80; i++ {
				r.PullCatchupFromLeader()
				last = getLastAppliedLogID()
				if msg.LogID <= last {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "duplicate": true})
					return
				}
				if msg.LogID == last+1 {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			last = getLastAppliedLogID()
			if msg.LogID > last+1 {
				log.Printf("[%s] Log gap after catch-up: have %d need %d", r.nodeID, last, msg.LogID)
				go r.PullCatchupFromLeader()
				http.Error(w, "gap", http.StatusServiceUnavailable)
				return
			}
		}
		if err := ApplyLogEntry(msg.Operation, msg.Table, msg.Data); err != nil {
			log.Printf("[%s] Apply log_id=%d failed: %v", r.nodeID, msg.LogID, err)
			http.Error(w, "apply failed", http.StatusInternalServerError)
			return
		}
		mirrorReplicationLog(msg.LogID, string(msg.Operation), msg.Table, msg.Data)
		if err := setLastAppliedLogID(msg.LogID); err != nil {
			log.Printf("[%s] set last applied: %v", r.nodeID, err)
		}
		log.Printf("[%s] [FOLLOWER] PASSIVE-REPL: applied log_id=%d %s on %s (received from leader's replication log)", r.nodeID, msg.LogID, msg.Operation, msg.Table)

	case "HEARTBEAT":
		if r.election != nil && msg.LeaderTerm > 0 {
			r.election.AdoptTermIfHigher(msg.LeaderTerm)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type CatchupEntry struct {
	ID        int64  `json:"id"`
	OpType    string `json:"op_type"`
	TableName string `json:"table_name"`
	Payload   string `json:"payload"`
}

func HandleCatchup(w http.ResponseWriter, req *http.Request) {
	rs := GetReplicationService()
	if rs == nil {
		http.Error(w, "replication unavailable", http.StatusServiceUnavailable)
		return
	}
	afterStr := req.URL.Query().Get("after_id")
	limitStr := req.URL.Query().Get("limit")
	var afterID int64
	if afterStr != "" {
		afterID, _ = strconv.ParseInt(afterStr, 10, 64)
	}
	limit := 500
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 && v <= 2000 {
			limit = v
		}
	}
	rows, err := fetchLogEntriesAfter(afterID, limit)
	if err != nil {
		http.Error(w, "query failed", http.StatusInternalServerError)
		return
	}
	out := make([]CatchupEntry, 0, len(rows))
	for _, row := range rows {
		out = append(out, CatchupEntry{
			ID:        row.ID,
			OpType:    row.OpType,
			TableName: row.EntityTable,
			Payload:   row.Payload,
		})
	}
	lt := int64(0)
	if rs.election != nil {
		lt = rs.election.GetCurrentTerm()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"leader_term": lt,
		"entries":     out,
	})
}

func (r *ReplicationService) fetchPeerLastApplied(addr string) (int64, error) {
	client, err := notflixrpc.DialRPC(addr)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	var status notflixrpc.Status
	err = client.Call("Replication.GetStatus", struct{}{}, &status)
	if err != nil {
		return 0, err
	}
	return status.LastAppliedID, nil
}

func (r *ReplicationService) findPeerWithMaxLog() (bestAddr string, maxLog int64) {
	r.mu.RLock()
	httpNodes := append([]string(nil), r.clusterNodes...)
	rpcNodes := append([]string(nil), r.rpcNodes...)
	r.mu.RUnlock()
	maxLog = -1
	for i, httpAddr := range httpNodes {
		if httpAddr == r.address {
			continue
		}
		var rpcAddr string
		if i < len(rpcNodes) {
			rpcAddr = rpcNodes[i]
		} else {
			rpcAddr = httpAddr
		}
		la, err := r.fetchPeerLastApplied(rpcAddr)
		if err != nil {
			continue
		}
		if la > maxLog {
			maxLog = la
			bestAddr = httpAddr
		}
	}
	return bestAddr, maxLog
}

func (r *ReplicationService) pullCatchupFromPeer(peerAddr string) int {
	if peerAddr == "" || peerAddr == r.address {
		return 0
	}

	rpcAddr := r.httpToRPCAddr(peerAddr)
	client, err := notflixrpc.DialRPC(rpcAddr)
	if err != nil {
		log.Printf("[%s] RPC dial failed to %s: %v", r.nodeID, peerAddr, err)
		return 0
	}
	defer client.Close()

	last := getLastAppliedLogID()
	var entries []notflixrpc.LogEntry
	err = client.Call("Replication.GetCatchupEntries", notflixrpc.CatchupArgs{AfterID: last, Limit: 500}, &entries)
	if err != nil {
		log.Printf("[%s] catchup RPC failed from %s: %v", r.nodeID, peerAddr, err)
		return 0
	}

	applied := 0
	for _, ent := range entries {
		last := getLastAppliedLogID()
		if ent.ID <= last {
			continue
		}
		if ent.ID > last+1 {
			log.Printf("[%s] catchup: gap at %d (have %d) from %s", r.nodeID, ent.ID, last, peerAddr)
			return applied
		}
		opType := OperationType(ent.OpType)
		if err := ApplyLogEntry(opType, ent.TableName, ent.Payload); err != nil {
			log.Printf("[%s] catchup apply id=%d: %v", r.nodeID, ent.ID, err)
			return applied
		}
		mirrorReplicationLog(ent.ID, ent.OpType, ent.TableName, ent.Payload)
		if err := setLastAppliedLogID(ent.ID); err != nil {
			log.Printf("[%s] catchup set last: %v", r.nodeID, err)
			return applied
		}
		applied++
	}
	if applied > 0 {
		log.Printf("[%s] [CATCH-UP] Synchronized %d replication log entries from peer %s (local log now at %d)", r.nodeID, applied, peerAddr, getLastAppliedLogID())
	}
	return applied
}

func (r *ReplicationService) SyncReplicationBeforeLeadership() {
	log.Printf("[%s] [CATCH-UP] Starting pre-leadership sync — ensuring this node has the latest replication log before becoming leader", r.nodeID)
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		self := getLastAppliedLogID()
		bestAddr, maxLog := r.findPeerWithMaxLog()
		if bestAddr == "" || maxLog <= self {
			log.Printf("[%s] [CATCH-UP] Pre-leadership sync complete — local log at %d, fully caught up", r.nodeID, self)
			return
		}
		log.Printf("[%s] [CATCH-UP] Pre-leadership sync: local_log=%d, best_peer=%s (peer_log=%d) — pulling entries", r.nodeID, self, bestAddr, maxLog)
		before := self
		r.pullCatchupFromPeer(bestAddr)
		if getLastAppliedLogID() == before {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func (r *ReplicationService) PullCatchupFromLeader() {
	if r.election == nil || r.election.IsCurrentLeader() {
		// Leaders don't need to catch up from themselves
		return
	}
	for i := 0; i < 20; i++ {
		self := getLastAppliedLogID()
		bestAddr, maxLog := r.findPeerWithMaxLog()
		if bestAddr == "" || maxLog <= self {
			break
		}
		n := r.pullCatchupFromPeer(bestAddr)
		if n == 0 {
			break
		}
	}
}

func (r *ReplicationService) StartReplicationHeartbeat() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if r.election == nil {
			continue
		}
		_, leaderAddr := r.getLeaderFromElection()

		if leaderAddr == r.address {
			msg := ReplicationMessage{
				Type:       "HEARTBEAT",
				LeaderTerm: r.election.GetCurrentTerm(),
				Timestamp:  time.Now(),
			}
			body, _ := json.Marshal(msg)

			r.mu.RLock()
			followerAddrs := make([]string, len(r.followerAddrs))
			copy(followerAddrs, r.followerAddrs)
			r.mu.RUnlock()

			for _, addr := range followerAddrs {
				go func(address string) {
					r.sendReplication(address, body)
				}(addr)
			}
		}
	}
}

func (r *ReplicationService) StartCatchupWorker() {
	log.Printf("[%s] [CATCH-UP] Catch-up worker started — will periodically sync replication log from leader/peers", r.nodeID)
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if r.election == nil || r.election.IsCurrentLeader() {
			continue
		}
		r.PullCatchupFromLeader()
	}
}

func (r *ReplicationService) getLeaderFromElection() (string, string) {
	if r.election == nil {
		return "", ""
	}
	return r.election.GetLeader()
}

func (r *ReplicationService) GetOutboxSize() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.outbox)
}

func (r *ReplicationService) GetCircuitBreakerStatus() map[string]string {
	status := r.circuitBreaker.GetAllFollowers()
	result := make(map[string]string)
	for addr, info := range status {
		if info.Status == StatusDown && time.Now().Before(info.DownUntil) {
			remaining := time.Until(info.DownUntil).Seconds()
			result[addr] = fmt.Sprintf("down (%.0fs)", remaining)
		} else {
			result[addr] = "up"
		}
	}
	return result
}

type ReplicationStatus struct {
	NodeID           string            `json:"node_id"`
	Address          string            `json:"address"`
	OutboxSize       int               `json:"outbox_size"`
	LastAppliedLogID int64             `json:"last_applied_log_id"`
	CircuitBreakers  map[string]string `json:"circuit_breakers"`
	QuorumAcks       int               `json:"quorum_acks"`
	QuorumRequired   int               `json:"quorum_required"`
}

func GetReplicationStatus(w http.ResponseWriter, req *http.Request) {
	rs := GetReplicationService()
	if rs == nil {
		http.Error(w, "Replication service not initialized", http.StatusServiceUnavailable)
		return
	}

	rs.mu.RLock()
	qAcks := rs.lastQuorumAcks
	qReq := rs.lastQuorumRequired
	rs.mu.RUnlock()

	status := ReplicationStatus{
		NodeID:           rs.nodeID,
		Address:          rs.address,
		OutboxSize:       rs.GetOutboxSize(),
		LastAppliedLogID: getLastAppliedLogID(),
		CircuitBreakers:  rs.GetCircuitBreakerStatus(),
		QuorumAcks:       qAcks,
		QuorumRequired:   qReq,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (r *ReplicationService) sendReplicationRPC(addr string, msg *ReplicationMessage) error {
	rpcAddr := r.httpToRPCAddr(addr)
	client, err := notflixrpc.DialRPC(rpcAddr)
	if err != nil {
		return err
	}
	defer client.Close()

	args := notflixrpc.ReplArgs{
		LogID:      msg.LogID,
		LeaderTerm: msg.LeaderTerm,
		Operation:  string(msg.Operation),
		Table:      msg.Table,
		Data:       msg.Data,
	}

	var reply notflixrpc.ReplReply
	return client.Call("Replication.HandleReplication", args, &reply)
}

// sendReplicationSync sends a replication RPC and returns true if the follower ACKed.
func (r *ReplicationService) sendReplicationSync(addr string, opType OperationType, table, data string, logID, leaderTerm int64) bool {
	rpcAddr := r.httpToRPCAddr(addr)
	client, err := notflixrpc.DialRPC(rpcAddr)
	if err != nil {
		return false
	}
	defer client.Close()

	args := notflixrpc.ReplArgs{
		LogID:      logID,
		LeaderTerm: leaderTerm,
		Operation:  string(opType),
		Table:      table,
		Data:       data,
	}

	var reply notflixrpc.ReplReply
	if err := client.Call("Replication.HandleReplication", args, &reply); err != nil {
		return false
	}
	return reply.Ack
}

func (r *ReplicationService) httpToRPCAddr(httpAddr string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i, clusterAddr := range r.clusterNodes {
		if clusterAddr == httpAddr && i < len(r.rpcNodes) {
			return r.rpcNodes[i]
		}
	}
	return httpAddr
}

func (r *ReplicationService) GetAddress() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.address
}

func (r *ReplicationService) GetRPCAddress() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.rpcAddress
}

func (r *ReplicationService) GetClusterNodes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.clusterNodes
}

func (r *ReplicationService) GetRPCNodes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.rpcNodes
}

func (r *ReplicationService) HandleRPCReplication(args *notflixrpc.ReplArgs) int64 {
	msg := ReplicationMessage{
		Type:       "REPLICATE",
		LogID:      args.LogID,
		LeaderTerm: args.LeaderTerm,
		Operation:  OperationType(args.Operation),
		Table:      args.Table,
		Data:       args.Data,
		Timestamp:  time.Now(),
	}

	last := getLastAppliedLogID()
	if msg.LogID <= last {
		return last
	}

	if msg.LogID > last+1 {
		for i := 0; i < 80; i++ {
			r.PullCatchupFromLeader()
			last = getLastAppliedLogID()
			if msg.LogID <= last {
				return last
			}
			if msg.LogID == last+1 {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		last = getLastAppliedLogID()
		if msg.LogID > last+1 {
			go r.PullCatchupFromLeader()
			return last
		}
	}

	if err := ApplyLogEntry(msg.Operation, msg.Table, msg.Data); err != nil {
		log.Printf("[%s] Apply log_id=%d failed: %v", r.nodeID, msg.LogID, err)
		return getLastAppliedLogID()
	}

	mirrorReplicationLog(msg.LogID, string(msg.Operation), msg.Table, msg.Data)
	if err := setLastAppliedLogID(msg.LogID); err != nil {
		log.Printf("[%s] set last applied: %v", r.nodeID, err)
	}

	log.Printf("[%s] [FOLLOWER] PASSIVE-REPL: applied log_id=%d %s on %s (received from leader's replication log via RPC)", r.nodeID, msg.LogID, msg.Operation, msg.Table)
	return getLastAppliedLogID()
}

func (r *ReplicationService) GetRPCCatchupEntries(afterID int64, limit int) []notflixrpc.LogEntry {
	rows, err := fetchLogEntriesAfter(afterID, limit)
	if err != nil {
		return []notflixrpc.LogEntry{}
	}

	out := make([]notflixrpc.LogEntry, 0, len(rows))
	for _, row := range rows {
		out = append(out, notflixrpc.LogEntry{
			ID:        row.ID,
			OpType:    row.OpType,
			TableName: row.EntityTable,
			Payload:   row.Payload,
		})
	}
	return out
}

func (r *ReplicationService) GetRPCStatus() notflixrpc.Status {
	r.mu.RLock()
	followers := make([]string, len(r.followerAddrs))
	copy(followers, r.followerAddrs)
	r.mu.RUnlock()

	return notflixrpc.Status{
		NodeID:        r.nodeID,
		Address:       r.address,
		OutboxSize:    r.GetOutboxSize(),
		LastAppliedID: getLastAppliedLogID(),
		Followers:     followers,
	}
}

// func followerQuorumTarget(followerCount int) int {
// 	if followerCount == 0 {
// 		return 0
// 	}
// 	q := strings.ToLower(strings.TrimSpace(os.Getenv("REPLICATION_QUORUM")))
// 	if q == "majority" {
// 		return followerCount/2 + 1
// 	}
// 	if v := os.Getenv("REPLICATION_MIN_ACKS"); v != "" {
// 		if n, err := strconv.Atoi(v); err == nil {
// 			if n <= 0 {
// 				return 0
// 			}
// 			if n > followerCount {
// 				return followerCount
// 			}
// 			return n
// 		}
// 	}
// 	return 1
// }

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
