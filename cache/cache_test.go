package cache_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"proxy-cache/cache"
	"sync"
	"testing"
	"time"
)

func TestCacheFetch(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test response"))
	}))
	defer server.Close()

	resposneCache := cache.NewCache(5 * time.Minute)
	ctx := context.Background()

	data1, err := resposneCache.Fetch(ctx, server.URL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(data1) != "test response" {
		t.Errorf("Expected 'test response', got %s", string(data1))
	}
	if callCount != 1 {
		t.Errorf("Expected 1 server call, got %d", callCount)
	}

	data2, err := resposneCache.Fetch(ctx, server.URL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(data2) != "test response" {
		t.Errorf("Expected 'test response', got %s", string(data2))
	}
	if callCount != 1 {
		t.Errorf("Expected still 1 server call, got %d", callCount)
	}

	hits, misses, errors := resposneCache.GetStats()
	if hits != 1 {
		t.Errorf("Expected 1 hit, got %d", hits)
	}
	if misses != 1 {
		t.Errorf("Expected 1 miss, got %d", misses)
	}
	if errors != 0 {
		t.Errorf("Expected 0 errors, got %d", errors)
	}
}

func TestCacheConcurrency(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("concurrent response"))
	}))
	defer server.Close()

	renameCache := cache.NewCache(5 * time.Minute)
	ctx := context.Background()

	const numGoroutines = 10
	var wg sync.WaitGroup
	results := make([]string, numGoroutines)
	errors := make([]error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			data, err := renameCache.Fetch(ctx, server.URL)
			if err != nil {
				errors[index] = err
			} else {
				results[index] = string(data)
			}
		}(i)
	}

	wg.Wait()

	for i := 0; i < numGoroutines; i++ {
		if errors[i] != nil {
			t.Fatalf("Goroutine %d got error: %v", i, errors[i])
		}
		if results[i] != "concurrent response" {
			t.Errorf("Goroutine %d: Expected 'concurrent response', got %s", i, results[i])
		}
	}

	if callCount != 1 {
		t.Errorf("Expected 1 server call due to deduplication, got %d", callCount)
	}
}

func TestCacheTTL(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ttl response"))
	}))
	defer server.Close()

	responseCache := cache.NewCache(5 * time.Minute)
	ctx := context.Background()
	shortTTL := 10 * time.Millisecond

	data1, err := responseCache.Fetch(ctx, server.URL, shortTTL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(data1) != "ttl response" {
		t.Errorf("Expected 'ttl response', got %s", string(data1))
	}
	if callCount != 1 {
		t.Errorf("Expected 1 server call, got %d", callCount)
	}

	time.Sleep(20 * time.Millisecond)

	data2, err := responseCache.Fetch(ctx, server.URL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(data2) != "ttl response" {
		t.Errorf("Expected 'ttl response', got %s", string(data2))
	}
	if callCount != 2 {
		t.Errorf("Expected 2 server calls, got %d", callCount)
	}

	hits, misses, errs := responseCache.GetStats()
	if hits != 0 {
		t.Errorf("Expected 0 hits, got %d", hits)
	}
	if misses != 2 {
		t.Errorf("Expected 2 misses, got %d", misses)
	}
	if errs != 0 {
		t.Errorf("Expected 0 errors, got %d", errs)
	}
}

func TestCacheHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("server error"))
	}))
	defer server.Close()

	c := cache.NewCache(5 * time.Minute)
	ctx := context.Background()

	_, err := c.Fetch(ctx, server.URL)
	if err == nil {
		t.Fatal("Expected error for HTTP 500, got nil")
	}

	hits, misses, errs := c.GetStats()
	if hits != 0 {
		t.Errorf("Expected 0 hits, got %d", hits)
	}
	if misses != 1 {
		t.Errorf("Expected 1 miss, got %d", misses)
	}
	if errs != 1 {
		t.Errorf("Expected 1 error, got %d", errs)
	}
}

func TestCacheContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("response"))
	}))
	defer server.Close()

	c := cache.NewCache(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := c.Fetch(ctx, server.URL)
	if err == nil {
		t.Fatal("Expected context timeout error, got nil")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expected context.DeadlineExceeded, got %v", err)
	}
}

func TestCacheTTLVariations(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ttl test"))
	}))
	defer server.Close()

	c := cache.NewCache(100 * time.Millisecond)
	ctx := context.Background()

	_, err := c.Fetch(ctx, server.URL+"/default")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	_, err = c.Fetch(ctx, server.URL+"/short", 20*time.Millisecond)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	_, err = c.Fetch(ctx, server.URL+"/long", 500*time.Millisecond)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if callCount != 3 {
		t.Errorf("Expected 3 server calls, got %d", callCount)
	}

	time.Sleep(50 * time.Millisecond)

	initialCallCount := callCount

	_, err = c.Fetch(ctx, server.URL+"/default")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	_, err = c.Fetch(ctx, server.URL+"/short")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	_, err = c.Fetch(ctx, server.URL+"/long")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if callCount != initialCallCount+1 {
		t.Errorf("Expected %d server calls, got %d", initialCallCount+1, callCount)
	}
}
