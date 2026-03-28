package replication

import (
	"sync"
	"time"
)

type FollowerStatus string

const (
	StatusUp   FollowerStatus = "up"
	StatusDown FollowerStatus = "down"
)

type FollowerInfo struct {
	Status    FollowerStatus
	DownUntil time.Time
	FailCount int
	LastFail  time.Time
}

type CircuitBreaker struct {
	mu        sync.RWMutex
	followers map[string]*FollowerInfo
	downDur   time.Duration
	maxFails  int
}

func NewCircuitBreaker(downDuration time.Duration, maxFailures int) *CircuitBreaker {
	return &CircuitBreaker{
		followers: make(map[string]*FollowerInfo),
		downDur:   downDuration,
		maxFails:  maxFailures,
	}
}

func (cb *CircuitBreaker) RegisterFollower(id, address string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if _, exists := cb.followers[address]; !exists {
		cb.followers[address] = &FollowerInfo{
			Status: StatusUp,
		}
	}
}

func (cb *CircuitBreaker) RecordSuccess(address string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if info, exists := cb.followers[address]; exists {
		info.FailCount = 0
		info.Status = StatusUp
	}
}

func (cb *CircuitBreaker) RecordFailure(address string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	info, exists := cb.followers[address]
	if !exists {
		info = &FollowerInfo{}
		cb.followers[address] = info
	}

	info.FailCount++
	info.LastFail = time.Now()

	if info.FailCount >= cb.maxFails {
		info.Status = StatusDown
		info.DownUntil = time.Now().Add(cb.downDur)
	}
}

func (cb *CircuitBreaker) IsAvailable(address string) bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	info, exists := cb.followers[address]
	if !exists {
		return true
	}

	if info.Status == StatusUp {
		return true
	}

	if time.Now().After(info.DownUntil) {
		return true
	}

	return false
}

func (cb *CircuitBreaker) GetAvailableFollowers() []string {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	var available []string
	for addr, info := range cb.followers {
		if info.Status == StatusUp || time.Now().After(info.DownUntil) {
			available = append(available, addr)
		}
	}
	return available
}

func (cb *CircuitBreaker) GetAllFollowers() map[string]*FollowerInfo {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	result := make(map[string]*FollowerInfo)
	for k, v := range cb.followers {
		result[k] = v
	}
	return result
}

func (cb *CircuitBreaker) Reset(address string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if info, exists := cb.followers[address]; exists {
		info.Status = StatusUp
		info.FailCount = 0
	}
}
