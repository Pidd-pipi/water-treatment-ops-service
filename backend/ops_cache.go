package main

import (
	"sync"
	"time"
)

// CacheEntry 是化验结果缓存中的一条记录。
type CacheEntry struct {
	Key       string
	Value     string
	ExpiresAt time.Time
}

// SampleCache 是带 TTL 的化验结果缓存，限定最大条目数。
type SampleCache struct {
	mu      sync.RWMutex
	entries map[string]CacheEntry
	maxSize int
	clock   OpsClock
	hits    int
	misses  int
}

func newSampleCache(maxSize int, clock OpsClock) *SampleCache {
	if maxSize < 1 {
		maxSize = 1000
	}
	return &SampleCache{entries: make(map[string]CacheEntry), maxSize: maxSize, clock: clock}
}

// Set 写入一条缓存，TTL 小于等于 0 表示永不过期。
func (c *SampleCache) Set(key, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	expires := time.Time{}
	if ttl > 0 {
		expires = c.clock.Now().Add(ttl)
	}
	c.entries[key] = CacheEntry{Key: key, Value: value, ExpiresAt: expires}
}

// Get 读取缓存，过期条目视为未命中并从缓存中移除。
func (c *SampleCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		c.misses++
		return "", false
	}
	now := c.clock.Now()
	if !entry.ExpiresAt.IsZero() && now.After(entry.ExpiresAt) {
		delete(c.entries, key)
		c.misses++
		return "", false
	}
	c.hits++
	return entry.Value, true
}

// Size 返回当前缓存条目数。
func (c *SampleCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Stats 返回缓存命中统计。
type CacheStats struct {
	Size   int `json:"size"`
	Hits   int `json:"hits"`
	Misses int `json:"misses"`
}

func (c *SampleCache) Stats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return CacheStats{Size: len(c.entries), Hits: c.hits, Misses: c.misses}
}

// EvictExpired 清掉全部已过期条目，返回被清理的数量。
func (c *SampleCache) EvictExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()
	removed := 0
	for key, entry := range c.entries {
		if !entry.ExpiresAt.IsZero() && now.After(entry.ExpiresAt) {
			delete(c.entries, key)
			removed++
		}
	}
	return removed
}
