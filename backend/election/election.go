package election

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	notflixrpc "github.com/patel-mann/notflix/backend/rpc"
)

type Node struct {
	ID       string    `json:"id"`
	Address  string    `json:"address"`
	Priority int64     `json:"priority"`
	IsLeader bool      `json:"is_leader"`
	LastSeen time.Time `json:"last_seen"`
}

type Message struct {
	Type      string    `json:"type"`
	FromID    string    `json:"from_id"`
	FromAddr  string    `json:"from_addr"`
	Priority  int64     `json:"priority"`
	Term      int64     `json:"term"`
	Timestamp time.Time `json:"timestamp"`
}

type ElectionService struct {
	mu           sync.RWMutex
	NodeID       string
	Address      string
	RPCAddress   string
	Priority     int64
	IsLeader     bool
	LeaderID     string
	LeaderAddr   string
	Nodes        map[string]*Node
	ClusterNodes []string
	RPCNodes     []string
	DataDir      string

	CurrentTerm int64
	startedAt   time.Time

	isElecting     atomic.Bool
	lastElection   atomic.Int64
	leaderLostTime atomic.Value
}

var (
	electionInstance *ElectionService
	electionOnce     sync.Once

	// PreLeadershipHook runs after shouldDeferLeadershipClaim and before this node is marked leader.
	// Used to replicate state from the most up-to-date peer (log-aware failover).
	PreLeadershipHook func()
)

func GetElectionService() *ElectionService {
	return electionInstance
}

func NewElectionService(opts ...ElectionOption) (*ElectionService, error) {
	var err error
	electionOnce.Do(func() {
		clusterNodesStr := os.Getenv("CLUSTER_NODES")
		var clusterNodes []string
		if clusterNodesStr != "" {
			clusterNodes = parseNodes(clusterNodesStr)
		}

		rpcNodesStr := os.Getenv("RPC_NODES")
		var rpcNodes []string
		if rpcNodesStr != "" {
			rpcNodes = parseNodes(rpcNodesStr)
		}

		nodeID := getEnv("NODE_ID", "node-1")
		priority := extractNodePriority(nodeID)
		httpAddr := getEnv("NODE_ADDR", "127.0.0.1:8080")
		rpcAddr := getEnv("RPC_PORT", ":8080")
		if !strings.HasPrefix(rpcAddr, ":") {
			rpcAddr = ":" + rpcAddr
		}
		portNum := strings.TrimPrefix(rpcAddr, ":")
		rpcAddr = "127.0.0.1:" + portNum

		electionInstance = &ElectionService{
			NodeID:       nodeID,
			Address:      httpAddr,
			RPCAddress:   rpcAddr,
			Priority:     priority,
			IsLeader:     false,
			LeaderID:     "",
			LeaderAddr:   "",
			Nodes:        make(map[string]*Node),
			ClusterNodes: clusterNodes,
			RPCNodes:     rpcNodes,
			DataDir:      getEnv("ELECTION_DATA_DIR", "./election-data"),
		}

		electionInstance.Nodes[electionInstance.NodeID] = &Node{
			ID:       electionInstance.NodeID,
			Address:  electionInstance.Address,
			Priority: electionInstance.Priority,
			IsLeader: false,
			LastSeen: time.Now(),
		}
		electionInstance.startedAt = time.Now()
		electionInstance.CurrentTerm = electionInstance.loadTermFromDisk()

		err = nil
	})

	if err != nil {
		return nil, err
	}
	return electionInstance, nil
}

func extractNodePriority(nodeID string) int64 {
	parts := strings.Split(nodeID, "-")
	if len(parts) == 2 {
		if num, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
			return num
		}
	}
	return 0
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

type ElectionOption func(*ElectionService)

func WithNodeID(id string) ElectionOption {
	return func(e *ElectionService) { e.NodeID = id }
}

func WithAddress(addr string) ElectionOption {
	return func(e *ElectionService) { e.Address = addr }
}

func WithClusterNodes(nodes []string) ElectionOption {
	return func(e *ElectionService) { e.ClusterNodes = nodes }
}

func (e *ElectionService) GetPriority() int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Priority
}

func (e *ElectionService) GetAddress() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Address
}

func (e *ElectionService) GetClusterNodes() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.ClusterNodes
}

func (e *ElectionService) GetRPCNodes() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.RPCNodes
}

func (e *ElectionService) GetRPCAddress() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.RPCAddress
}

func (e *ElectionService) httpToRPCAddr(httpAddr string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for i, clusterAddr := range e.ClusterNodes {
		if clusterAddr == httpAddr && i < len(e.RPCNodes) {
			return e.RPCNodes[i]
		}
	}
	return httpAddr
}

func (e *ElectionService) IsCurrentLeader() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.IsLeader
}

func (e *ElectionService) GetLeader() (string, string) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.LeaderID, e.LeaderAddr
}

func (e *ElectionService) StartElection() {
	if e.isElecting.Load() {
		return
	}

	now := time.Now().Unix()
	if now-e.lastElection.Load() < 2 {
		return
	}

	if !e.isElecting.CompareAndSwap(false, true) {
		return
	}
	defer e.isElecting.Store(false)
	e.lastElection.Store(now)

	e.mu.Lock()
	e.CurrentTerm++
	e.persistTerm()
	e.IsLeader = false
	term := e.CurrentTerm
	e.mu.Unlock()

	log.Printf("[%s] Starting Bully election (priority: %d, term: %d)...", e.NodeID, e.Priority, term)

	e.mu.RLock()
	higherPriorityNodes := e.getHigherPriorityNodesFromKnown()
	e.mu.RUnlock()

	if len(higherPriorityNodes) == 0 {
		log.Printf("[%s] No higher priority nodes found, claiming victory", e.NodeID)
		e.becomeLeader()
		return
	}

	msg := Message{
		Type:      "ELECTION",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Priority:  e.Priority,
		Term:      term,
		Timestamp: time.Now(),
	}

	for _, node := range higherPriorityNodes {
		go e.sendMessage(node.Address, msg)
	}

	go e.waitForAnswers(term)
}

func (e *ElectionService) getHigherPriorityNodesFromKnown() []*Node {
	var higher []*Node
	for _, n := range e.Nodes {
		if n.Priority > e.Priority {
			higher = append(higher, n)
		}
	}
	sort.Slice(higher, func(i, j int) bool {
		return higher[i].Priority > higher[j].Priority
	})
	return higher
}

func (e *ElectionService) waitForAnswers(electionTerm int64) {
	timeout := time.After(4 * time.Second)

	for {
		e.mu.RLock()
		ct := e.CurrentTerm
		e.mu.RUnlock()
		if ct > electionTerm {
			log.Printf("[%s] Election for term %d superseded (now at %d), aborting", e.NodeID, electionTerm, ct)
			return
		}

		select {
		case <-timeout:
			e.mu.RLock()
			hasHigher := false
			for _, n := range e.Nodes {
				if n.Priority <= e.Priority {
					continue
				}
				if !n.LastSeen.IsZero() && time.Since(n.LastSeen) < 10*time.Second {
					hasHigher = true
					break
				}
			}
			e.mu.RUnlock()

			if hasHigher {
				log.Printf("[%s] Waiting for coordinator message...", e.NodeID)
				return
			}

			log.Printf("[%s] No response from higher nodes, claiming victory", e.NodeID)
			e.becomeLeader()
			return
		case <-time.After(1 * time.Second):
			e.mu.RLock()
			stillHasHigher := false
			for _, n := range e.Nodes {
				if n.Priority > e.Priority && !n.LastSeen.IsZero() && time.Since(n.LastSeen) < 10*time.Second {
					stillHasHigher = true
					break
				}
			}
			e.mu.RUnlock()

			if !stillHasHigher {
				log.Printf("[%s] All higher nodes down, claiming victory", e.NodeID)
				e.becomeLeader()
				return
			}
		}
	}
}

func (e *ElectionService) sendMessage(addr string, msg Message) {
	rpcAddr := e.httpToRPCAddr(addr)
	client, err := notflixrpc.DialRPC(rpcAddr)
	if err != nil {
		return
	}
	defer client.Close()

	rpcMsg := notflixrpc.Message{
		Type:      msg.Type,
		FromID:    msg.FromID,
		FromAddr:  msg.FromAddr,
		Priority:  msg.Priority,
		Term:      msg.Term,
		Timestamp: msg.Timestamp,
	}

	var reply notflixrpc.Empty
	err = client.Call("Election.HandleMessage", rpcMsg, &reply)
	if err != nil {
		log.Printf("[%s] RPC call to %s failed: %v", e.NodeID, addr, err)
	}
}

func (e *ElectionService) HandleRPCMessage(msg *notflixrpc.Message) {
	e.mu.Lock()
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		Priority: msg.Priority,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()

	m := Message{
		Type:      msg.Type,
		FromID:    msg.FromID,
		FromAddr:  msg.FromAddr,
		Priority:  msg.Priority,
		Term:      msg.Term,
		Timestamp: msg.Timestamp,
	}

	switch msg.Type {
	case "ELECTION":
		e.handleElectionMessage(m)
	case "ANSWER":
		e.handleAnswerMessage(m)
	case "COORDINATOR":
		e.handleCoordinatorMessage(m)
	case "HEARTBEAT":
		e.handleHeartbeatMessage(m)
	}
}

func (e *ElectionService) GetRPCClusterInfo() notflixrpc.ClusterInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return notflixrpc.ClusterInfo{
		NodeID:      e.NodeID,
		Address:     e.Address,
		Priority:    e.Priority,
		IsLeader:    e.IsLeader,
		LeaderID:    e.LeaderID,
		LeaderAddr:  e.LeaderAddr,
		CurrentTerm: e.CurrentTerm,
	}
}

func (e *ElectionService) HandleMessage(w http.ResponseWriter, r *http.Request) {
	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid message", http.StatusBadRequest)
		return
	}

	e.mu.Lock()
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		Priority: msg.Priority,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()

	switch msg.Type {
	case "ELECTION":
		e.handleElectionMessage(msg)
	case "ANSWER":
		e.handleAnswerMessage(msg)
	case "COORDINATOR":
		e.handleCoordinatorMessage(msg)
	case "HEARTBEAT":
		e.handleHeartbeatMessage(msg)
	}

	w.Header().Set("Content-Type", "application/json")
	e.mu.RLock()
	ackTerm := e.CurrentTerm
	e.mu.RUnlock()
	json.NewEncoder(w).Encode(Message{
		Type:      "ACK",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Priority:  e.Priority,
		Term:      ackTerm,
		Timestamp: time.Now(),
	})
}

// handleElectionMessage processes an incoming ELECTION message.
//
// Fix: a stable leader that outranks the sender suppresses it with an ANSWER
// and returns immediately — without calling AdoptTermIfHigher. The old code
// always adopted the sender's term first, which caused AdoptTermIfHigher to
// step down a freshly elected leader in a race window during startup.
func (e *ElectionService) handleElectionMessage(msg Message) {
	log.Printf("[%s] Received ELECTION from %s (priority: %d)", e.NodeID, msg.FromID, msg.Priority)

	e.mu.RLock()
	isLeader := e.IsLeader
	myPriority := e.Priority
	currentTerm := e.CurrentTerm
	e.mu.RUnlock()

	// If I am already the leader and outrank the sender, suppress them without
	// adopting their term. Adopting their term would trigger AdoptTermIfHigher
	// to step us down (wasLeader=true path), destabilising the cluster.
	if isLeader && myPriority > msg.Priority {
		log.Printf("[%s] Suppressing ELECTION from lower-priority %s (%d > %d) — I am stable leader",
			e.NodeID, msg.FromID, myPriority, msg.Priority)
		go e.sendMessage(msg.FromAddr, Message{
			Type:      "ANSWER",
			FromID:    e.NodeID,
			FromAddr:  e.Address,
			Priority:  myPriority,
			Term:      currentTerm,
			Timestamp: time.Now(),
		})
		return
	}

	// If the sender outranks us, step down immediately if we were the leader.
	if msg.Priority > myPriority {
		e.mu.Lock()
		if e.IsLeader {
			log.Printf("[%s] Stepped down: received ELECTION from higher-priority node %s", e.NodeID, msg.FromID)
			e.IsLeader = false
			e.LeaderID = ""
			e.LeaderAddr = ""
		}
		e.mu.Unlock()
	}

	e.AdoptTermIfHigher(msg.Term)

	if e.Priority > msg.Priority {
		log.Printf("[%s] Sending ANSWER to %s (I have higher priority %d > %d)", e.NodeID, msg.FromID, e.Priority, msg.Priority)
		e.mu.RLock()
		t := e.CurrentTerm
		e.mu.RUnlock()
		go e.sendMessage(msg.FromAddr, Message{
			Type:      "ANSWER",
			FromID:    e.NodeID,
			FromAddr:  e.Address,
			Priority:  e.Priority,
			Term:      t,
			Timestamp: time.Now(),
		})
		go e.StartElection()
	} else {
		log.Printf("[%s] Ignoring ELECTION from %s (equal or higher priority)", e.NodeID, msg.FromID)
		// Sender has higher/equal priority - DEFER to them
		log.Printf("[%s] Deferring to %s (sender priority %d >= %d)", e.NodeID, msg.FromID, msg.Priority, e.Priority)
	}
}

func (e *ElectionService) handleAnswerMessage(msg Message) {
	log.Printf("[%s] Received ANSWER from %s", e.NodeID, msg.FromID)

	e.mu.Lock()
	if node, exists := e.Nodes[msg.FromID]; exists {
		node.LastSeen = time.Now()
		node.Address = msg.FromAddr
		node.Priority = msg.Priority
	} else {
		e.Nodes[msg.FromID] = &Node{
			ID:       msg.FromID,
			Address:  msg.FromAddr,
			Priority: msg.Priority,
			LastSeen: time.Now(),
		}
	}
	e.mu.Unlock()
}

func (e *ElectionService) handleCoordinatorMessage(msg Message) {
	e.mu.Lock()
	if msg.Term < e.CurrentTerm {
		e.mu.Unlock()
		log.Printf("[%s] Ignoring stale COORDINATOR from %s (term %d < local %d)", e.NodeID, msg.FromID, msg.Term, e.CurrentTerm)
		return
	}

	if e.Priority > msg.Priority {
		e.mu.Unlock()
		log.Printf("[%s] Rejecting COORDINATOR from %s because local priority %d > %d — challenging", e.NodeID, msg.FromID, e.Priority, msg.Priority)
		go e.StartElection()
		return
	}
	e.CurrentTerm = msg.Term
	e.persistTerm()
	e.IsLeader = false
	e.LeaderID = msg.FromID
	e.LeaderAddr = msg.FromAddr
	e.mu.Unlock()

	log.Printf("[%s] Accepting %s at %s as LEADER (term %d)", e.NodeID, msg.FromID, msg.FromAddr, msg.Term)
}

func (e *ElectionService) handleHeartbeatMessage(msg Message) {
	e.mu.Lock()
	if msg.Term < e.CurrentTerm {
		e.mu.Unlock()
		return
	}
	if e.Priority > msg.Priority {
		e.mu.Unlock()
		log.Printf("[%s] Rejecting HEARTBEAT from %s because local priority %d > %d — challenging", e.NodeID, msg.FromID, e.Priority, msg.Priority)
		go e.StartElection()
		return
	}
	e.CurrentTerm = msg.Term
	e.persistTerm()
	e.LeaderID = msg.FromID
	e.LeaderAddr = msg.FromAddr
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		Priority: msg.Priority,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()
}

func (e *ElectionService) becomeLeader() {
	e.mu.Lock()
	if e.IsLeader {
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()

	if e.shouldDeferLeadershipClaim() {
		return
	}

	if PreLeadershipHook != nil {
		PreLeadershipHook()
	}

	e.mu.Lock()
	if e.IsLeader {
		e.mu.Unlock()
		return
	}
	e.IsLeader = true
	e.LeaderID = e.NodeID
	e.LeaderAddr = e.Address
	e.mu.Unlock()
	e.mu.Lock()
	if e.IsLeader {
		e.mu.Unlock()
		return
	}
	e.IsLeader = true
	e.LeaderID = e.NodeID
	e.LeaderAddr = e.Address

	// Update own node entry so MonitorLeader doesn't think we're down
	if _, exists := e.Nodes[e.NodeID]; !exists {
		e.Nodes[e.NodeID] = &Node{
			ID:       e.NodeID,
			Address:  e.Address,
			Priority: e.Priority,
			IsLeader: true,
			LastSeen: time.Now(),
		}
	} else {
		e.Nodes[e.NodeID].IsLeader = true
		e.Nodes[e.NodeID].LastSeen = time.Now()
	}
	e.mu.Unlock()

	e.mu.RLock()
	t := e.CurrentTerm
	e.mu.RUnlock()
	log.Printf("[%s] I am now the LEADER! (priority: %d, term: %d)", e.NodeID, e.Priority, t)

	e.BroadcastCoordinator()
	go e.StartHeartbeat()
}

func (e *ElectionService) BroadcastCoordinator() {
	e.mu.RLock()
	term := e.CurrentTerm
	clusterNodes := make([]string, len(e.ClusterNodes))
	copy(clusterNodes, e.ClusterNodes)
	e.mu.RUnlock()

	msg := Message{
		Type:      "COORDINATOR",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Priority:  e.Priority,
		Term:      term,
		Timestamp: time.Now(),
	}

	for _, nodeAddr := range clusterNodes {
		if nodeAddr == e.Address {
			continue
		}
		go e.sendMessage(nodeAddr, msg)
	}
}

func (e *ElectionService) BroadcastHeartbeat() {
	e.mu.RLock()
	isLeader := e.IsLeader
	term := e.CurrentTerm
	clusterNodes := make([]string, len(e.ClusterNodes))
	copy(clusterNodes, e.ClusterNodes)
	e.mu.RUnlock()

	if !isLeader {
		return
	}

	msg := Message{
		Type:      "HEARTBEAT",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Priority:  e.Priority,
		Term:      term,
		Timestamp: time.Now(),
	}

	for _, nodeAddr := range clusterNodes {
		if nodeAddr == e.Address {
			continue
		}
		go e.sendMessage(nodeAddr, msg)
	}
}

func (e *ElectionService) MonitorLeader() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e.mu.RLock()
		leaderID := e.LeaderID
		isLeader := e.IsLeader
		leaderNode := e.Nodes[leaderID]
		e.mu.RUnlock()

		if isLeader {
			continue
		}

		if leaderID == "" {
			if !isLeader && time.Since(e.startedAt) > 8*time.Second {
				log.Printf("[%s] No leader after startup, starting election", e.NodeID)
				e.StartElection()
			}
			continue
		}

		if leaderNode == nil {
			log.Printf("[%s] No info about leader %s, starting election", e.NodeID, leaderID)
			e.StartElection()
			continue
		}

		if time.Since(leaderNode.LastSeen) > 6*time.Second {
			log.Printf("[%s] Leader %s seems down (no heartbeat for 6s), starting election", e.NodeID, leaderID)
			e.StartElection()
		}
	}
}

func (e *ElectionService) StartHeartbeat() {
	if !e.IsCurrentLeader() {
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if e.IsCurrentLeader() {
			e.BroadcastHeartbeat()
		} else {
			return
		}
	}
}

type ClusterInfo struct {
	NodeID      string           `json:"node_id"`
	Address     string           `json:"address"`
	Priority    int64            `json:"priority"`
	IsLeader    bool             `json:"is_leader"`
	LeaderID    string           `json:"leader_id"`
	LeaderAddr  string           `json:"leader_addr"`
	CurrentTerm int64            `json:"current_term"`
	Nodes       map[string]*Node `json:"nodes"`
}

func GetClusterInfo(w http.ResponseWriter, r *http.Request) {
	e := GetElectionService()
	if e == nil {
		http.Error(w, "Election service not initialized", http.StatusServiceUnavailable)
		return
	}

	e.mu.RLock()
	info := ClusterInfo{
		NodeID:      e.NodeID,
		Address:     e.Address,
		Priority:    e.Priority,
		IsLeader:    e.IsLeader,
		LeaderID:    e.LeaderID,
		LeaderAddr:  e.LeaderAddr,
		CurrentTerm: e.CurrentTerm,
		Nodes:       e.Nodes,
	}
	e.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
