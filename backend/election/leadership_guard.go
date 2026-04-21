package election

import (
	"log"
	"strings"

	notflixrpc "github.com/patel-mann/notflix/backend/rpc"
)

func (e *ElectionService) shouldDeferLeadershipClaim() bool {
	if len(e.ClusterNodes) <= 1 {
		return false
	}

	e.mu.RLock()
	myTerm := e.CurrentTerm
	myAddr := e.Address
	myID := e.NodeID
	e.mu.RUnlock()

	maxPeerTerm := myTerm

	for idx, rpcAddr := range e.RPCNodes {
		httpAddr := rpcAddr
		if idx < len(e.ClusterNodes) {
			httpAddr = e.ClusterNodes[idx]
		}
		if httpAddr == myAddr {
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

		if info.CurrentTerm > maxPeerTerm {
			maxPeerTerm = info.CurrentTerm
		}

		if info.IsLeader && info.Priority > e.Priority {
			log.Printf("[%s] Deferring leadership: active LEADER %s has higher priority (%d > %d)", e.NodeID, info.NodeID, info.Priority, e.Priority)
			if info.CurrentTerm > myTerm {
				e.AdoptTermIfHigher(info.CurrentTerm)
			}
			return true
		}

		if info.IsLeader && info.LeaderAddr != "" && !strings.EqualFold(info.LeaderAddr, myAddr) {
			if info.Priority == e.Priority && info.LeaderID != myID {
				log.Printf("[%s] Deferring: existing leader has same priority", e.NodeID)
				return true
			}
		}
	}

	if maxPeerTerm > myTerm {
		log.Printf("[%s] Adopting higher peer term %d (local was %d) to overthrow lower-priority nodes", e.NodeID, maxPeerTerm, myTerm)
		e.AdoptTermIfHigher(maxPeerTerm)
	}
	return false
}
