package election

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Node struct {
	ID       string    `json:"id"`
	Address  string    `json:"address"`
	Clock    int64     `json:"clock"`
	IsLeader bool      `json:"is_leader"`
	LastSeen time.Time `json:"last_seen"`
}

type Message struct {
	Type      string    `json:"type"`
	FromID    string    `json:"from_id"`
	FromAddr  string    `json:"from_addr"`
	Clock     int64     `json:"clock"`
	Timestamp time.Time `json:"timestamp"`
}

type ElectionService struct {
	mu           sync.RWMutex
	NodeID       string
	Address      string
	Clock        int64
	IsLeader     bool
	LeaderID     string
	LeaderAddr   string
	Nodes        map[string]*Node
	ClusterNodes []string
	DataDir      string
}

var (
	electionInstance *ElectionService
	electionOnce     sync.Once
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

		electionInstance = &ElectionService{
			NodeID:       getEnv("NODE_ID", "node-1"),
			Address:      getEnv("NODE_ADDR", "127.0.0.1:8080"),
			Clock:        0,
			IsLeader:     false,
			LeaderID:     "",
			LeaderAddr:   "",
			Nodes:        make(map[string]*Node),
			ClusterNodes: clusterNodes,
			DataDir:      getEnv("ELECTION_DATA_DIR", "./election-data"),
		}

		electionInstance.Nodes[electionInstance.NodeID] = &Node{
			ID:       electionInstance.NodeID,
			Address:  electionInstance.Address,
			Clock:    0,
			IsLeader: false,
			LastSeen: time.Now(),
		}

		err = nil
	})

	if err != nil {
		return nil, err
	}
	return electionInstance, nil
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

func (e *ElectionService) IncrementClock() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Clock++
	return e.Clock
}

func (e *ElectionService) UpdateClock(receivedClock int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if receivedClock > e.Clock {
		e.Clock = receivedClock
	}
}

func (e *ElectionService) GetClock() int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Clock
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
	e.mu.Lock()
	e.IsLeader = false
	e.mu.Unlock()

	log.Printf("[%s] Starting leader election...", e.NodeID)

	msg := Message{
		Type:      "ELECTION",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Clock:     e.IncrementClock(),
		Timestamp: time.Now(),
	}

	for _, nodeAddr := range e.ClusterNodes {
		if nodeAddr == e.Address {
			continue
		}
		go e.sendMessage(nodeAddr, msg)
	}

	go e.checkElectionResult()
}

func (e *ElectionService) sendMessage(addr string, msg Message) {
	client := &http.Client{Timeout: 5 * time.Second}

	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[%s] Failed to marshal message: %v", e.NodeID, err)
		return
	}

	resp, err := client.Post("http://"+addr+"/election/recv", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		log.Printf("[%s] Failed to send message to %s: %v", e.NodeID, addr, err)
		return
	}
	defer resp.Body.Close()
}

func (e *ElectionService) HandleMessage(w http.ResponseWriter, r *http.Request) {
	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid message", http.StatusBadRequest)
		return
	}

	e.UpdateClock(msg.Clock)
	e.IncrementClock()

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
	json.NewEncoder(w).Encode(Message{
		Type:      "ACK",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Clock:     e.GetClock(),
		Timestamp: time.Now(),
	})
}

func (e *ElectionService) handleElectionMessage(msg Message) {
	e.mu.Lock()
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		Clock:    msg.Clock,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()

	log.Printf("[%s] Received ELECTION from %s (clock: %d)", e.NodeID, msg.FromID, msg.Clock)

	e.IncrementClock()
	answerMsg := Message{
		Type:      "ANSWER",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Clock:     e.GetClock(),
		Timestamp: time.Now(),
	}
	go e.sendMessage(msg.FromAddr, answerMsg)
}

func (e *ElectionService) handleAnswerMessage(msg Message) {
	e.mu.Lock()
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		Clock:    msg.Clock,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()

	log.Printf("[%s] Received ANSWER from %s", e.NodeID, msg.FromID)
}

func (e *ElectionService) handleCoordinatorMessage(msg Message) {
	e.mu.Lock()
	e.IsLeader = false
	e.LeaderID = msg.FromID
	e.LeaderAddr = msg.FromAddr
	e.mu.Unlock()

	log.Printf("[%s] New coordinator is %s at %s", e.NodeID, msg.FromID, msg.FromAddr)

	e.IncrementClock()
	e.BroadcastHeartbeat()
}

func (e *ElectionService) handleHeartbeatMessage(msg Message) {
	e.mu.Lock()
	e.LeaderID = msg.FromID
	e.LeaderAddr = msg.FromAddr
	e.Nodes[msg.FromID] = &Node{
		ID:       msg.FromID,
		Address:  msg.FromAddr,
		LastSeen: time.Now(),
	}
	e.mu.Unlock()
}

func (e *ElectionService) checkElectionResult() {
	time.Sleep(3 * time.Second)

	e.mu.RLock()
	var nodes []*Node
	for _, n := range e.Nodes {
		nodes = append(nodes, n)
	}
	e.mu.RUnlock()

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})

	if len(nodes) > 0 {
		winner := nodes[0]
		log.Printf("[%s] leader is  %s", e.NodeID, winner.ID)

		if winner.ID == e.NodeID {
			e.becomeLeader()
		} else {
			e.mu.Lock()
			e.IsLeader = false
			e.LeaderID = winner.ID
			e.LeaderAddr = winner.Address
			e.mu.Unlock()
			log.Printf("[%s] Leader is %s", e.NodeID, winner.ID)
		}
	}
}

func (e *ElectionService) becomeLeader() {
	e.mu.Lock()
	e.IsLeader = true
	e.LeaderID = e.NodeID
	e.LeaderAddr = e.Address
	e.mu.Unlock()

	log.Printf("[%s] I am now the LEADER!", e.NodeID)

	e.BroadcastCoordinator()
	go e.StartHeartbeat()
}

func (e *ElectionService) BroadcastCoordinator() {
	msg := Message{
		Type:      "COORDINATOR",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Clock:     e.IncrementClock(),
		Timestamp: time.Now(),
	}

	for _, nodeAddr := range e.ClusterNodes {
		if nodeAddr == e.Address {
			continue
		}
		go e.sendMessage(nodeAddr, msg)
	}
}

func (e *ElectionService) BroadcastHeartbeat() {
	msg := Message{
		Type:      "HEARTBEAT",
		FromID:    e.NodeID,
		FromAddr:  e.Address,
		Clock:     e.IncrementClock(),
		Timestamp: time.Now(),
	}

	for _, nodeAddr := range e.ClusterNodes {
		if nodeAddr == e.Address {
			continue
		}
		go e.sendMessage(nodeAddr, msg)
	}
}

func (e *ElectionService) MonitorLeader() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e.mu.RLock()
		leaderID := e.LeaderID
		isLeader := e.IsLeader
		e.mu.RUnlock()

		if !isLeader && leaderID != "" {
			e.mu.RLock()
			leaderNode := e.Nodes[leaderID]
			e.mu.RUnlock()

			if leaderNode != nil && time.Since(leaderNode.LastSeen) > 10*time.Second {
				log.Printf("[%s] Leader %s seems down, starting election", e.NodeID, leaderID)
				e.StartElection()
			}
		}
	}
}

func (e *ElectionService) StartHeartbeat() {
	if !e.IsLeader {
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if e.IsLeader {
			e.BroadcastHeartbeat()
		}
	}
}

type ClusterInfo struct {
	NodeID     string           `json:"node_id"`
	Address    string           `json:"address"`
	IsLeader   bool             `json:"is_leader"`
	LeaderID   string           `json:"leader_id"`
	LeaderAddr string           `json:"leader_addr"`
	Clock      int64            `json:"clock"`
	Nodes      map[string]*Node `json:"nodes"`
}

func GetClusterInfo(w http.ResponseWriter, r *http.Request) {
	e := GetElectionService()
	if e == nil {
		http.Error(w, "Election service not initialized", http.StatusServiceUnavailable)
		return
	}

	e.mu.RLock()
	info := ClusterInfo{
		NodeID:     e.NodeID,
		Address:    e.Address,
		IsLeader:   e.IsLeader,
		LeaderID:   e.LeaderID,
		LeaderAddr: e.LeaderAddr,
		Clock:      e.Clock,
		Nodes:      e.Nodes,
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

func (e *ElectionService) ExplicitlyReplicate(subPath string, data interface{}) {
	e.mu.RLock()
	var followers []string
	for _, node := range e.Nodes {
		// 只发送给除自己以外的节点
		if node.Address != e.Address {
			followers = append(followers, node.Address)
		}
	}
	e.mu.RUnlock()

	// 遍历所有从节点并发送数据
	for _, addr := range followers {
		// 使用协程异步发送，避免阻塞主线程
		go func(target string) {
			// 1. 序列化数据
			payload, err := json.Marshal(data)
			if err != nil {
				log.Printf("[Replication] Marshal error: %v", err)
				return
			}

			// 2. 构造内部同步 URL (对应你在 main.go 注册的路径)
			url := "http://" + target + "/internal/replicate" + subPath

			// 3. 发送 POST 请求
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Post(url, "application/json", bytes.NewBuffer(payload))
			if err != nil {
				log.Printf("[Replication] Failed to forward to %s: %v", target, err)
				return
			}
			defer resp.Body.Close()

			log.Printf("[Replication] Successfully forwarded update to %s", target)
		}(addr)
	}
}
