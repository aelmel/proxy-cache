package cache

import "sync"

type Stats struct {
	mu     sync.RWMutex
	Hits   int64
	Misses int64
	Errors int64
}

func NewStats() *Stats {
	return &Stats{}
}

func (s *Stats) RecordHit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Hits++
}

func (s *Stats) RecordMiss() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Misses++
}

func (s *Stats) RecordError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Errors++
}

func (s *Stats) Get() (hits, misses, errors int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Hits, s.Misses, s.Errors
}