package election

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type peerClusterInfo struct {
	NodeID      string `json:"node_id"`
	Address     string `json:"address"`
	Priority    int64  `json:"priority"`
	CurrentTerm int64  `json:"current_term"`
	LeaderID    string `json:"leader_id"`
	LeaderAddr  string `json:"leader_addr"`
	IsLeader    bool   `json:"is_leader"`
}


func (e *ElectionService) DiscoverCluster(ctx context.Context) {
	if len(e.ClusterNodes) <= 1 {
		log.Printf("[%s] Single-node or empty cluster, starting election", e.NodeID)
		go e.StartElection()
		return
	}

	var maxTerm int64
	e.mu.RLock()
	maxTerm = e.CurrentTerm
	e.mu.RUnlock()

	var (
		foundLeaderID   string
		foundLeaderAddr string
		foundLeaderTerm int64
		sawLiveLeader   bool
	)

	client := &http.Client{Timeout: 2 * time.Second}

	for _, addr := range e.ClusterNodes {
		if addr == e.Address {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/cluster/info", nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		func() {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return
			}
			var info peerClusterInfo
			if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
				return
			}
			// Register the peer's real identity in our Nodes map.
			if info.NodeID != "" && info.NodeID != e.NodeID {
				peerAddr := info.Address
				if peerAddr == "" {
					peerAddr = addr // fallback to the address we connected to
				}
				e.mu.Lock()
				e.Nodes[info.NodeID] = &Node{
					ID:       info.NodeID,
					Address:  peerAddr,
					Priority: info.Priority,
					IsLeader: info.IsLeader,
					LastSeen: time.Now(),
				}
				e.mu.Unlock()
			}
			if info.CurrentTerm > maxTerm {
				maxTerm = info.CurrentTerm
			}
			if info.IsLeader && info.LeaderAddr != "" {
				sawLiveLeader = true
				foundLeaderID = info.LeaderID
				foundLeaderAddr = info.LeaderAddr
				foundLeaderTerm = info.CurrentTerm
			}
			if !info.IsLeader && info.LeaderAddr != "" && info.LeaderAddr != e.Address {
				if foundLeaderAddr == "" {
					foundLeaderID = info.LeaderID
					foundLeaderAddr = info.LeaderAddr
					foundLeaderTerm = info.CurrentTerm
				}
			}
		}()
	}

	e.mu.Lock()
	if maxTerm > e.CurrentTerm {
		e.CurrentTerm = maxTerm
		e.persistTerm()
	}
	e.mu.Unlock()

	if sawLiveLeader && foundLeaderAddr != "" && !strings.EqualFold(foundLeaderAddr, e.Address) {
		e.mu.Lock()
		e.IsLeader = false
		e.LeaderID = foundLeaderID
		e.LeaderAddr = foundLeaderAddr
		if foundLeaderTerm > e.CurrentTerm {
			e.CurrentTerm = foundLeaderTerm
			e.persistTerm()
		}
		e.mu.Unlock()
		log.Printf("[%s] Discovery: following leader %s at %s (term %d)", e.NodeID, foundLeaderID, foundLeaderAddr, e.CurrentTerm)
		return
	}

	if foundLeaderAddr == e.Address {
		e.mu.Lock()
		e.IsLeader = false
		e.LeaderID = ""
		e.LeaderAddr = ""
		e.mu.Unlock()
		log.Printf("[%s] Discovery: peers still list this node as leader; rejoining as follower until new coordinator", e.NodeID)
		return
	}

	log.Printf("[%s] Discovery: no live leader found, starting election", e.NodeID)
	go e.StartElection()
}
