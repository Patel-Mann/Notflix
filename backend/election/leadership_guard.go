package election

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// shouldDeferLeadershipClaim queries peers; returns true if this node must not become leader
// (another live leader or a strictly higher term elsewhere).
func (e *ElectionService) shouldDeferLeadershipClaim() bool {
	if len(e.ClusterNodes) <= 1 {
		return false
	}

	e.mu.RLock()
	myTerm := e.CurrentTerm
	myAddr := e.Address
	myID := e.NodeID
	e.mu.RUnlock()

	client := &http.Client{Timeout: 1500 * time.Millisecond}
	maxPeerTerm := myTerm

	for _, addr := range e.ClusterNodes {
		if addr == myAddr {
			continue
		}
		req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/cluster/info", nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			continue
		}
		var info ClusterInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			resp.Body.Close()
			continue
		}
		resp.Body.Close()

		if info.CurrentTerm > maxPeerTerm {
			maxPeerTerm = info.CurrentTerm
		}

		if info.Priority > e.Priority {
			log.Printf("[%s] Deferring leadership: active peer %s has higher priority (%d > %d)", e.NodeID, addr, info.Priority, e.Priority)
			if info.CurrentTerm > myTerm {
				e.adoptTerm(info.CurrentTerm)
			}
			return true
		}

		if info.IsLeader && info.LeaderAddr != "" && !strings.EqualFold(info.LeaderAddr, myAddr) {
			if info.Priority == e.Priority && info.LeaderID != myID {
				// Same priority (shouldn't happen in pure bully, but just in case), defer to existing leader
				log.Printf("[%s] Deferring: existing leader has same priority", e.NodeID)
				return true
			}
		}
	}

	if maxPeerTerm > myTerm {
		log.Printf("[%s] Adopting higher peer term %d (local was %d) to overthrow lower-priority nodes", e.NodeID, maxPeerTerm, myTerm)
		e.adoptTerm(maxPeerTerm)
	}
	return false
}
