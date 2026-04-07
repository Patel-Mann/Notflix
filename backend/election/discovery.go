package election

import (
	"context"
	"log"
	"strings"
	"time"

	notflixrpc "github.com/patel-mann/notflix/backend/rpc"
)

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
		foundLeaderID       string
		foundLeaderAddr     string
		foundLeaderTerm     int64
		foundLeaderPriority int64
		sawLiveLeader       bool
	)

	for idx, rpcAddr := range e.RPCNodes {
		// Derive the corresponding HTTP address for this peer
		httpAddr := rpcAddr
		if idx < len(e.ClusterNodes) {
			httpAddr = e.ClusterNodes[idx]
		}
		if httpAddr == e.Address {
			continue
		}

		client, err := notflixrpc.DialRPC(rpcAddr)
		if err != nil {
			continue
		}

		var info notflixrpc.ClusterInfo
		err = client.Call("Election.GetClusterInfo", struct{}{}, &info)
		client.Close()
		if err != nil {
			continue
		}

		if info.NodeID != "" && info.NodeID != e.NodeID {
			peerAddr := info.Address
			if peerAddr == "" {
				peerAddr = httpAddr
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
			foundLeaderPriority = info.Priority
		}

		if !info.IsLeader && info.LeaderAddr != "" && info.LeaderAddr != e.Address {
			if foundLeaderAddr == "" {
				foundLeaderID = info.LeaderID
				foundLeaderAddr = info.LeaderAddr
				foundLeaderTerm = info.CurrentTerm
			}
		}
	}

	e.mu.Lock()
	if maxTerm > e.CurrentTerm {
		e.CurrentTerm = maxTerm
		e.persistTerm()
	}
	e.mu.Unlock()

	if sawLiveLeader && foundLeaderAddr != "" && !strings.EqualFold(foundLeaderAddr, e.Address) {
		// Bully rule: if we outrank the discovered leader, challenge it
		if e.Priority > foundLeaderPriority {
			log.Printf("[%s] Discovery: found leader %s (priority %d) but I have higher priority %d — challenging",
				e.NodeID, foundLeaderID, foundLeaderPriority, e.Priority)
			e.AdoptTermIfHigher(foundLeaderTerm)
			go e.StartElection()
			return
		}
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
