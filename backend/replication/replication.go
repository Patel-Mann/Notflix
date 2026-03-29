package replication

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/patel-mann/notflix/backend/db"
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
	mu             sync.RWMutex
	nodeID         string
	address        string
	clusterNodes   []string
	followerAddrs  []string
	outbox         []ReplicationOp
	circuitBreaker *CircuitBreaker
	httpClient     *http.Client
	replicating    bool
	lastHeartbeat  time.Time
	election       electionInfo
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
		clusterNodes := parseNodes(getEnv("CLUSTER_NODES", ""))

		var followerAddrs []string
		for _, node := range clusterNodes {
			if node != address {
				followerAddrs = append(followerAddrs, node)
			}
		}

		replicationInstance = &ReplicationService{
			nodeID:         getEnv("NODE_ID", "node-1"),
			address:        address,
			clusterNodes:   clusterNodes,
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

		go replicationInstance.retryWorker()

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

// followerQuorumTarget returns how many distinct follower ACKs are required before a write is committed.
// REPLICATION_QUORUM=majority uses strict majority of followers. Default is 1 when followers exist.
func followerQuorumTarget(followerCount int) int {
	if followerCount == 0 {
		return 0
	}
	q := strings.ToLower(strings.TrimSpace(os.Getenv("REPLICATION_QUORUM")))
	if q == "majority" {
		return followerCount/2 + 1
	}
	if v := os.Getenv("REPLICATION_MIN_ACKS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n <= 0 {
				return 0
			}
			if n > followerCount {
				return followerCount
			}
			return n
		}
	}
	return 1
}

func (r *ReplicationService) GetAddress() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.address
}

func (r *ReplicationService) GetClusterNodes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.clusterNodes
}

func (r *ReplicationService) ReplicateAsync(opType OperationType, table string, data interface{}) {
	if r.election == nil || !r.election.IsCurrentLeader() {
		return
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("[%s] Failed to marshal replication data: %v", r.nodeID, err)
		return
	}

	entry := db.ReplicationLogEntry{
		OpType:      string(opType),
		EntityTable: table,
		Payload:     string(dataBytes),
	}
	if err := db.DB.Create(&entry).Error; err != nil {
		log.Printf("[%s] replication log insert failed: %v", r.nodeID, err)
		return
	}
	if err := setLastAppliedLogID(entry.ID); err != nil {
		log.Printf("[%s] leader setLastApplied: %v", r.nodeID, err)
	}

	op := ReplicationOp{
		ID:        entry.ID,
		Type:      opType,
		Table:     table,
		Data:      string(dataBytes),
		CreatedAt: time.Now(),
		Attempts:  0,
	}

	r.mu.Lock()
	r.outbox = append(r.outbox, op)
	r.mu.Unlock()

	log.Printf("[%s] Queued %s on %s log_id=%d", r.nodeID, opType, table, entry.ID)
	leaderTerm := r.election.GetCurrentTerm()
	go r.sendToFollowers(opType, table, string(dataBytes), entry.ID, leaderTerm)
}

// ReplicateWithQuorum persists the op, waits for follower ACKs (per REPLICATION_QUORUM / REPLICATION_MIN_ACKS),
// and returns ErrReplicationQuorum if the threshold is not met. On failure the new log row is removed.
func (r *ReplicationService) ReplicateWithQuorum(opType OperationType, table string, data interface{}) error {
	if r.election == nil || !r.election.IsCurrentLeader() {
		return nil
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("[%s] Failed to marshal replication data: %v", r.nodeID, err)
		return err
	}

	entry := db.ReplicationLogEntry{
		OpType:      string(opType),
		EntityTable: table,
		Payload:     string(dataBytes),
	}
	if err := db.DB.Create(&entry).Error; err != nil {
		log.Printf("[%s] replication log insert failed: %v", r.nodeID, err)
		return err
	}

	r.mu.RLock()
	fc := len(r.followerAddrs)
	r.mu.RUnlock()
	minAcks := followerQuorumTarget(fc)
	if minAcks == 0 {
		setLastAppliedLogID(entry.ID)
		leaderTerm := r.election.GetCurrentTerm()
		go r.sendToFollowers(opType, table, string(dataBytes), entry.ID, leaderTerm)
		return nil
	}

	leaderTerm := r.election.GetCurrentTerm()
	msg := ReplicationMessage{
		Type:       "REPLICATE",
		LogID:      entry.ID,
		LeaderTerm: leaderTerm,
		Operation:  opType,
		Table:      table,
		Data:       string(dataBytes),
		Timestamp:  time.Now(),
	}
	body, err := json.Marshal(msg)
	if err != nil {
		_ = deleteReplicationLogEntry(entry.ID)
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	ok := r.sendToFollowersSync(ctx, body, minAcks)
	if ok < minAcks {
		if err := deleteReplicationLogEntry(entry.ID); err != nil {
			log.Printf("[%s] rollback replication log id=%d: %v", r.nodeID, entry.ID, err)
		}
		return fmt.Errorf("%w: got %d acks, need %d", ErrReplicationQuorum, ok, minAcks)
	}

	setLastAppliedLogID(entry.ID)
	go r.sendToFollowers(opType, table, string(dataBytes), entry.ID, leaderTerm)
	log.Printf("[%s] Replicated %s on %s log_id=%d (quorum %d/%d)", r.nodeID, opType, table, entry.ID, ok, minAcks)
	return nil
}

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
			log.Printf("[%s] Skipping %s (circuit open)", r.nodeID, addr)
			continue
		}

		go func(address string) {
			err := r.sendReplication(address, body)
			if err != nil {
				r.circuitBreaker.RecordFailure(address)
				log.Printf("[%s] Replication failed to %s: %v", r.nodeID, address, err)
			} else {
				r.circuitBreaker.RecordSuccess(address)
			}
		}(addr)
	}
}

func (r *ReplicationService) sendReplication(addr string, body []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.httpClient.Timeout)
	defer cancel()
	return r.sendReplicationCtx(ctx, addr, body)
}

func (r *ReplicationService) sendReplicationCtx(ctx context.Context, addr string, reqBody []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/replication/recv", bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil
	}
	// 409 = stale leader term (real conflict). Gap uses 503 so it is not confused with success paths.
	snip, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	msg := strings.TrimSpace(string(snip))
	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("unexpected status: %d: %s", resp.StatusCode, msg)
	}
	return fmt.Errorf("unexpected status: %d: %s", resp.StatusCode, msg)
}

func (r *ReplicationService) sendToFollowersSync(ctx context.Context, bodyTemplate []byte, minAcks int) int {
	r.mu.RLock()
	addrs := make([]string, len(r.followerAddrs))
	copy(addrs, r.followerAddrs)
	r.mu.RUnlock()

	if minAcks <= 0 {
		return 0
	}

	var okCount int32
	var wg sync.WaitGroup
	for _, addr := range addrs {
		if !r.circuitBreaker.IsAvailable(addr) {
			continue
		}
		wg.Add(1)
		go func(address string) {
			defer wg.Done()
			bodyCopy := append([]byte(nil), bodyTemplate...)
			err := r.sendReplicationCtx(ctx, address, bodyCopy)
			if err != nil {
				r.circuitBreaker.RecordFailure(address)
				log.Printf("[%s] Quorum replication failed to %s: %v", r.nodeID, address, err)
				return
			}
			r.circuitBreaker.RecordSuccess(address)
			atomic.AddInt32(&okCount, 1)
		}(addr)
	}
	wg.Wait()
	return int(atomic.LoadInt32(&okCount))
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
			log.Printf("[%s] Reject REPLICATE log_id=%d stale leader term %d", r.nodeID, msg.LogID, msg.LeaderTerm)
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
		log.Printf("[%s] Applied REPLICATE log_id=%d %s %s", r.nodeID, msg.LogID, msg.Operation, msg.Table)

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
	// Any member may serve catch-up from its local replication_log (follower mirror or leader log).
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
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/replication/status", nil)
	if err != nil {
		return 0, err
	}
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("status %d", resp.StatusCode)
	}
	var st ReplicationStatus
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return 0, err
	}
	return st.LastAppliedLogID, nil
}

// findPeerWithMaxLog returns the reachable peer with the highest last_applied_log_id (excluding self).
func (r *ReplicationService) findPeerWithMaxLog() (bestAddr string, maxLog int64) {
	r.mu.RLock()
	nodes := append([]string(nil), r.clusterNodes...)
	r.mu.RUnlock()
	maxLog = -1
	for _, addr := range nodes {
		if addr == r.address {
			continue
		}
		la, err := r.fetchPeerLastApplied(addr)
		if err != nil {
			continue
		}
		if la > maxLog {
			maxLog = la
			bestAddr = addr
		}
	}
	return bestAddr, maxLog
}

// pullCatchupFromPeer fetches and applies replication_log entries after our last_applied from peerAddr.
func (r *ReplicationService) pullCatchupFromPeer(peerAddr string) int {
	if peerAddr == "" || peerAddr == r.address {
		return 0
	}
	last := getLastAppliedLogID()
	url := fmt.Sprintf("http://%s/replication/catchup?after_id=%d&limit=500", peerAddr, last)
	resp, err := r.httpClient.Get(url)
	if err != nil {
		log.Printf("[%s] catchup GET failed from %s: %v", r.nodeID, peerAddr, err)
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("[%s] catchup HTTP %d from %s", r.nodeID, resp.StatusCode, peerAddr)
		return 0
	}
	var body struct {
		LeaderTerm int64 `json:"leader_term"`
		Entries    []struct {
			ID        int64  `json:"id"`
			OpType    string `json:"op_type"`
			TableName string `json:"table_name"`
			Payload   string `json:"payload"`
		} `json:"entries"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		log.Printf("[%s] catchup decode: %v", r.nodeID, err)
		return 0
	}
	if r.election != nil && body.LeaderTerm > 0 {
		r.election.AdoptTermIfHigher(body.LeaderTerm)
	}
	applied := 0
	for _, ent := range body.Entries {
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
		log.Printf("[%s] Catch-up from %s: %d entries (now at %d)", r.nodeID, peerAddr, applied, getLastAppliedLogID())
	}
	return applied
}

// SyncReplicationBeforeLeadership pulls from the most up-to-date peer until we match cluster max log
// (or timeout). Prevents a high-priority but stale node from serving as leader with missing writes.
func (r *ReplicationService) SyncReplicationBeforeLeadership() {
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		self := getLastAppliedLogID()
		bestAddr, maxLog := r.findPeerWithMaxLog()
		if bestAddr == "" || maxLog <= self {
			return
		}
		before := self
		r.pullCatchupFromPeer(bestAddr)
		if getLastAppliedLogID() == before {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func (r *ReplicationService) PullCatchupFromLeader() {
	if r.election == nil || r.election.IsCurrentLeader() {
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

func (r *ReplicationService) retryWorker() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		if len(r.outbox) == 0 {
			r.mu.Unlock()
			continue
		}

		var remaining []ReplicationOp
		leaderTerm := int64(0)
		if r.election != nil {
			leaderTerm = r.election.GetCurrentTerm()
		}
		for _, op := range r.outbox {
			op.Attempts++
			backoff := time.Duration(min(pow(2, op.Attempts), 60)) * time.Second

			if time.Since(op.CreatedAt) < backoff {
				remaining = append(remaining, op)
				continue
			}

			if op.Attempts >= 20 {
				log.Printf("[%s] Dropping replication op after 20 attempts: %s on %s", r.nodeID, op.Type, op.Table)
				continue
			}

			log.Printf("[%s] Retrying %s on %s (attempt %d)", r.nodeID, op.Type, op.Table, op.Attempts)
			go r.sendToFollowers(op.Type, op.Table, op.Data, op.ID, leaderTerm)
			remaining = append(remaining, op)
		}

		r.outbox = remaining
		r.mu.Unlock()
	}
}

func pow(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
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
}

func GetReplicationStatus(w http.ResponseWriter, req *http.Request) {
	rs := GetReplicationService()
	if rs == nil {
		http.Error(w, "Replication service not initialized", http.StatusServiceUnavailable)
		return
	}

	status := ReplicationStatus{
		NodeID:           rs.nodeID,
		Address:          rs.address,
		OutboxSize:       rs.GetOutboxSize(),
		LastAppliedLogID: getLastAppliedLogID(),
		CircuitBreakers:  rs.GetCircuitBreakerStatus(),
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
