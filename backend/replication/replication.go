package replication

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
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
	Type      string        `json:"type"`
	Operation OperationType `json:"operation"`
	Table     string        `json:"table"`
	Data      string        `json:"data"`
	Timestamp time.Time     `json:"timestamp"`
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
}

var (
	replicationInstance *ReplicationService
	replicationOnce     sync.Once
)

func GetReplicationService() *ReplicationService {
	return replicationInstance
}

func NewReplicationService(electionService interface {
	GetLeader() (string, string)
	GetAddress() string
	GetClusterNodes() []string
}) (*ReplicationService, error) {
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
				Timeout: 5 * time.Second,
			},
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
	r.mu.Lock()
	defer r.mu.Unlock()

	dataBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("[%s] Failed to marshal replication data: %v", r.nodeID, err)
		return
	}

	op := ReplicationOp{
		Type:      opType,
		Table:     table,
		Data:      string(dataBytes),
		CreatedAt: time.Now(),
		Attempts:  0,
	}

	r.outbox = append(r.outbox, op)

	log.Printf("[%s] Queued %s on %s for replication", r.nodeID, opType, table)
	go r.sendToFollowers(opType, table, string(dataBytes))
}

func (r *ReplicationService) sendToFollowers(opType OperationType, table, data string) {
	r.mu.RLock()
	followerAddrs := make([]string, len(r.followerAddrs))
	copy(followerAddrs, r.followerAddrs)
	r.mu.RUnlock()

	msg := ReplicationMessage{
		Type:      "REPLICATE",
		Operation: opType,
		Table:     table,
		Data:      data,
		Timestamp: time.Now(),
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
	req, err := http.NewRequest("POST", "http://"+addr+"/replication/recv", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	return nil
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
		log.Printf("[%s] Received REPLICATE: %s on %s", r.nodeID, msg.Operation, msg.Table)
	case "HEARTBEAT":
		log.Printf("[%s] Received REPLICATION_HEARTBEAT from %s", r.nodeID, msg.Timestamp)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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
			go r.sendToFollowers(op.Type, op.Table, op.Data)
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
		r.mu.RLock()
		_, leaderAddr := r.getLeaderFromElection()
		r.mu.RUnlock()

		if leaderAddr == r.address {
			msg := ReplicationMessage{
				Type:      "HEARTBEAT",
				Timestamp: time.Now(),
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

func (r *ReplicationService) getLeaderFromElection() (string, string) {
	return "", ""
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
	NodeID          string            `json:"node_id"`
	Address         string            `json:"address"`
	OutboxSize      int               `json:"outbox_size"`
	CircuitBreakers map[string]string `json:"circuit_breakers"`
}

func GetReplicationStatus(w http.ResponseWriter, req *http.Request) {
	rs := GetReplicationService()
	if rs == nil {
		http.Error(w, "Replication service not initialized", http.StatusServiceUnavailable)
		return
	}

	status := ReplicationStatus{
		NodeID:          rs.nodeID,
		Address:         rs.address,
		OutboxSize:      rs.GetOutboxSize(),
		CircuitBreakers: rs.GetCircuitBreakerStatus(),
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
