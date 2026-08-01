package stats

import (
	"sync"
	"time"
)

type SafeStats struct {
	mu sync.Mutex // memory reserve

	succeeded int // 0 success

	failed int // 1 FAILURE yoki 2 INVALID

	totalMB float64

	totalTime time.Duration
}

func New() *SafeStats {
	return &SafeStats{}
}

func (s *SafeStats) RecordSuccess(sizeMB float64, dur time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.succeeded++
	s.totalMB += sizeMB
	s.totalTime += dur
}

func (s *SafeStats) RecordFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.failed++
}

func (s *SafeStats) Snapshot() (succeeded, failed int, totalMB float64, totalDur time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.succeeded, s.failed, s.totalMB, s.totalTime
}
