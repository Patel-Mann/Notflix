package election

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type termFile struct {
	CurrentTerm int64 `json:"current_term"`
}

func (e *ElectionService) termFilePath() string {
	return filepath.Join(e.DataDir, "current_term.json")
}

func (e *ElectionService) loadTermFromDisk() int64 {
	data, err := os.ReadFile(e.termFilePath())
	if err != nil {
		return 0
	}
	var tf termFile
	if err := json.Unmarshal(data, &tf); err != nil {
		return 0
	}
	return tf.CurrentTerm
}

func (e *ElectionService) persistTerm() {
	if err := os.MkdirAll(e.DataDir, 0750); err != nil {
		log.Printf("[%s] persistTerm mkdir: %v", e.NodeID, err)
		return
	}
	tf := termFile{CurrentTerm: e.CurrentTerm}
	data, err := json.Marshal(tf)
	if err != nil {
		log.Printf("[%s] persistTerm marshal: %v", e.NodeID, err)
		return
	}
	if err := os.WriteFile(e.termFilePath(), data, 0600); err != nil {
		log.Printf("[%s] persistTerm write: %v", e.NodeID, err)
	}
}

func (e *ElectionService) GetCurrentTerm() int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.CurrentTerm
}

func (e *ElectionService) adoptTerm(t int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if t > e.CurrentTerm {
		e.CurrentTerm = t
		e.persistTerm()
	}
}
