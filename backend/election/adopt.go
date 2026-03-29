package election

import (
	"log"
)

// AdoptTermIfHigher sets current_term to t when t is greater, persists, and steps down
// if this node thought it was leader (e.g. follower saw a newer leader term in replication)
func (e *ElectionService) AdoptTermIfHigher(t int64) {
	if t <= 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if t <= e.CurrentTerm {
		return
	}
	wasLeader := e.IsLeader
	e.CurrentTerm = t
	e.persistTerm()
	if wasLeader {
		e.IsLeader = false
		e.LeaderID = ""
		e.LeaderAddr = ""
		log.Printf("[%s] Stepped down: adopted higher term %d", e.NodeID, t)
	}
}
