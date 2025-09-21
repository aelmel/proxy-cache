package cache

import (
	"context"
	"log/slog"
	"proxy-cache/http"
	"sync"
	"sync/atomic"
	"time"
)

type Cache struct {
	storage    sync.Map
	defaultTTL time.Duration
	stats      *Stats

	fetchMu    sync.Mutex
	fetching   map[string]*fetchWaiter
	httpClient http.Client

	cleanupInterval   time.Duration
	lastCleanupTime   int64
	accessCount       int64
	cleanupEvery      int64
	lastCleanupAccess int64
}

type fetchResult struct {
	data []byte
	err  error
}

type fetchWaiter struct {
	wg     sync.WaitGroup
	done   chan struct{}
	result fetchResult
}

func NewCache(defaultTTL time.Duration) *Cache {
	httpClient := http.NewHTTPClient(30 * time.Second)
	now := time.Now().Unix()

	return &Cache{
		storage:           sync.Map{},
		defaultTTL:        defaultTTL,
		stats:             NewStats(),
		httpClient:        httpClient,
		fetching:          make(map[string]*fetchWaiter),
		cleanupInterval:   30 * time.Second,
		lastCleanupTime:   now,
		cleanupEvery:      1000,
		lastCleanupAccess: 0,
	}
}

func (c *Cache) Fetch(ctx context.Context, url string, ttlOverride ...time.Duration) ([]byte, error) {
	c.maybeCleanup()

	ttl := c.defaultTTL
	if len(ttlOverride) > 0 {
		ttl = ttlOverride[0]
	}

	if data := c.getFromCache(url); data != nil {
		c.stats.RecordHit()
		slog.Info("Cache HIT", "url", url)
		return data, nil
	}

	c.stats.RecordMiss()
	slog.Info("Cache MISS for URL", "url", url)

	c.fetchMu.Lock()
	waiter, exists := c.fetching[url]
	if exists {
		waiter.wg.Add(1)
		c.fetchMu.Unlock()
		slog.Info("Deduplicating concurrent fetch for URL", "url", url)

		select {
		case <-waiter.done:
			defer waiter.wg.Done()
			return waiter.result.data, waiter.result.err
		case <-ctx.Done():
			waiter.wg.Done()
			return nil, ctx.Err()
		}
	}

	waiter = &fetchWaiter{
		done: make(chan struct{}, 1),
	}

	waiter.wg.Add(1)
	c.fetching[url] = waiter
	c.fetchMu.Unlock()

	go func() {
		data, err := c.httpClient.Fetch(ctx, url)
		if err != nil {
			slog.Error("Error fetching URL", "url", url, "err", err.Error())
		}

		waiter.result.data = data
		waiter.result.err = err
		close(waiter.done)
	}()

	go func() {
		waiter.wg.Wait()

		c.fetchMu.Lock()
		delete(c.fetching, url)
		c.fetchMu.Unlock()

		slog.Debug("Completed fetch operation and cleanup", "url", url)
	}()

	select {
	case <-waiter.done:
		defer waiter.wg.Done()
		if waiter.result.err != nil {
			c.stats.RecordError()
			slog.Info("Failed to fetch URL", "url", url, "err", waiter.result.err)
			return nil, waiter.result.err
		}

		c.setCache(url, waiter.result.data, ttl)
		slog.Debug("Successfully fetched and cached URL", "url", url)
		return waiter.result.data, nil
	case <-ctx.Done():
		waiter.wg.Done()
		return nil, ctx.Err()
	}
}

func (c *Cache) maybeCleanup() {
	currentAccess := atomic.AddInt64(&c.accessCount, 1)
	now := time.Now().Unix()

	shouldCleanupByTime := false
	shouldCleanupByAccess := false

	lastCleanupTime := atomic.LoadInt64(&c.lastCleanupTime)
	if now-lastCleanupTime >= int64(c.cleanupInterval.Seconds()) {
		shouldCleanupByTime = true
	}

	lastCleanupAccess := atomic.LoadInt64(&c.lastCleanupAccess)
	if currentAccess-lastCleanupAccess >= c.cleanupEvery {
		shouldCleanupByAccess = true
	}

	if shouldCleanupByTime || shouldCleanupByAccess {
		if shouldCleanupByTime && atomic.CompareAndSwapInt64(&c.lastCleanupTime, lastCleanupTime, now) {
			atomic.StoreInt64(&c.lastCleanupAccess, currentAccess)
			go c.backgroundCleanup("time-based")
		} else if shouldCleanupByAccess && atomic.CompareAndSwapInt64(&c.lastCleanupAccess, lastCleanupAccess, currentAccess) {
			atomic.StoreInt64(&c.lastCleanupTime, now)
			go c.backgroundCleanup("access-based")
		}
	}
}

func (c *Cache) backgroundCleanup(trigger string) {
	start := time.Now()
	cleaned := 0

	c.storage.Range(func(key, value interface{}) bool {
		e := value.(*entry)
		now := time.Now()

		if now.After(e.ExpiresAt) {
			c.storage.Delete(key)
			cleaned++
		}

		return true
	})

	if cleaned > 0 {
		slog.Debug("Background cleanup removed expired entries",
			"trigger", trigger,
			"cleaned", cleaned,
			"duration", time.Since(start))
	}
}

func (c *Cache) getFromCache(key string) []byte {
	value, exists := c.storage.Load(key)
	if !exists {
		return nil
	}

	entry := value.(*entry)

	if time.Now().After(entry.ExpiresAt) {
		c.storage.Delete(key)
		return nil
	}

	return entry.Data
}

func (c *Cache) setCache(key string, data []byte, ttl time.Duration) {
	entry := &entry{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}
	c.storage.Store(key, entry)
}

func (c *Cache) GetStats() (hits, misses, errors int64) {
	return c.stats.Get()
}
