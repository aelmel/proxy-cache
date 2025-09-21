package cache_test

import (
	"proxy-cache/cache"
	"sync"
	"testing"
)

func TestStats_RecordHit(t *testing.T) {
	stats := cache.NewStats()

	stats.RecordHit()
	stats.RecordHit()

	hits, misses, errors := stats.Get()
	if hits != 2 {
		t.Errorf("Expected 2 hits, got %d", hits)
	}
	if misses != 0 {
		t.Errorf("Expected 0 misses, got %d", misses)
	}
	if errors != 0 {
		t.Errorf("Expected 0 errors, got %d", errors)
	}
}

func TestStats_RecordMiss(t *testing.T) {
	stats := cache.NewStats()

	stats.RecordMiss()
	stats.RecordMiss()
	stats.RecordMiss()

	hits, misses, errors := stats.Get()
	if hits != 0 {
		t.Errorf("Expected 0 hits, got %d", hits)
	}
	if misses != 3 {
		t.Errorf("Expected 3 misses, got %d", misses)
	}
	if errors != 0 {
		t.Errorf("Expected 0 errors, got %d", errors)
	}
}

func TestStats_RecordError(t *testing.T) {
	stats := cache.NewStats()

	stats.RecordError()

	hits, misses, errors := stats.Get()
	if hits != 0 {
		t.Errorf("Expected 0 hits, got %d", hits)
	}
	if misses != 0 {
		t.Errorf("Expected 0 misses, got %d", misses)
	}
	if errors != 1 {
		t.Errorf("Expected 1 error, got %d", errors)
	}
}

func TestStats_ConcurrentAccess(t *testing.T) {
	stats := cache.NewStats()
	const numGoroutines = 100
	const operationsPerGoroutine = 10

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 3)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				stats.RecordHit()
			}
		}()
	}

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				stats.RecordMiss()
			}
		}()
	}

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				stats.RecordError()
			}
		}()
	}

	wg.Wait()

	expectedCount := int64(numGoroutines * operationsPerGoroutine)
	hits, misses, errors := stats.Get()

	if hits != expectedCount {
		t.Errorf("Expected %d hits, got %d", expectedCount, hits)
	}
	if misses != expectedCount {
		t.Errorf("Expected %d misses, got %d", expectedCount, misses)
	}
	if errors != expectedCount {
		t.Errorf("Expected %d errors, got %d", expectedCount, errors)
	}
}
