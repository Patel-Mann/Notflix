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

		// Track leader reported by followers — also capture their reported leader's priority
		if !info.IsLeader && info.LeaderAddr != "" && info.LeaderAddr != e.Address {
			if foundLeaderAddr == "" {
				foundLeaderID = info.LeaderID
				foundLeaderAddr = info.LeaderAddr
				foundLeaderTerm = info.CurrentTerm
			}
			// If a follower reports a leader, we need to know the leader's priority.
			// Look up the leader node in our discovered nodes table.
			e.mu.RLock()
			if leaderNode, ok := e.Nodes[info.LeaderID]; ok && leaderNode.Priority > 0 {
				foundLeaderPriority = leaderNode.Priority
			}
			e.mu.RUnlock()
		}
	}

	e.mu.Lock()
	if maxTerm > e.CurrentTerm {
		e.CurrentTerm = maxTerm
		e.persistTerm()
	}
	e.mu.Unlock()

	// -------------------------------------------------------------------
	// Bully algorithm: a rejoining node with higher priority MUST challenge
	// the current leader, regardless of how we discovered that leader
	// (directly or via follower reports).
	// -------------------------------------------------------------------

	if foundLeaderAddr != "" && !strings.EqualFold(foundLeaderAddr, e.Address) {
		// If we know the leader's priority and we outrank it — challenge (Bully rule)
		if foundLeaderPriority > 0 && e.Priority > foundLeaderPriority {
			log.Printf("[%s] BULLY: discovered leader %s (priority %d) but I have higher priority %d — triggering election",
				e.NodeID, foundLeaderID, foundLeaderPriority, e.Priority)
			e.AdoptTermIfHigher(foundLeaderTerm)
			go e.StartElection()
			return
		}

		// If we couldn't determine the leader's priority (only heard from followers
		// who don't report leader priority), derive it from the leader's node-ID.
		if foundLeaderPriority == 0 && foundLeaderID != "" {
			derivedPriority := extractNodePriority(foundLeaderID)
			if derivedPriority > 0 && e.Priority > derivedPriority {
				log.Printf("[%s] BULLY: discovered leader %s (derived priority %d) but I have higher priority %d — triggering election",
					e.NodeID, foundLeaderID, derivedPriority, e.Priority)
				e.AdoptTermIfHigher(foundLeaderTerm)
				go e.StartElection()
				return
			}
		}

		// Leader has equal or higher priority — follow it
		if sawLiveLeader || foundLeaderAddr != "" {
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
