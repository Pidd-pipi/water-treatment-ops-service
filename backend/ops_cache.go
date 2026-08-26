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

// SampleCache 是带 TTL 的化验结果缓存，限定最大条目数，并自带后台过期回收。
type SampleCache struct {
	mu       sync.RWMutex
	entries  map[string]CacheEntry
	maxSize  int
	clock    OpsClock
	hits     int
	misses   int
	stopCh   chan struct{}
	doneCh   chan struct{}
	running  bool
	interval time.Duration
}

// cacheSweepInterval 是后台回收过期条目的默认扫描间隔。
const cacheSweepInterval = 5 * time.Second

func newSampleCache(maxSize int, clock OpsClock) *SampleCache {
	if maxSize < 1 {
		maxSize = 1000
	}
	if clock.NowFunc == nil {
		clock = newOpsClock()
	}
	return &SampleCache{
		entries:  make(map[string]CacheEntry),
		maxSize:  maxSize,
		clock:    clock,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
		interval: cacheSweepInterval,
	}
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
	c.evictOverflowLocked()
}

// Get 读取缓存，过期条目视为未命中并从缓存中移除（惰性回收）。
func (c *SampleCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		c.misses++
		return "", false
	}
	if !entry.ExpiresAt.IsZero() && c.clock.Now().After(entry.ExpiresAt) {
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

// EvictExpired 清掉全部已过期条目，返回被清理的数量（主动回收）。
func (c *SampleCache) EvictExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.evictExpiredLocked()
}

// evictExpiredLocked 删除所有已过期条目，调用方需持有写锁。
func (c *SampleCache) evictExpiredLocked() int {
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

// evictOverflowLocked 在写入导致超出 maxSize 时按最旧优先淘汰多余条目。
// 已过期条目先于正常条目被淘汰；剩余按到期时间最早优先淘汰，
// 永不过期条目按插入后的稳定性兜底。调用方需持有写锁。
func (c *SampleCache) evictOverflowLocked() {
	if c.maxSize <= 0 {
		return
	}
	// 先清掉已过期条目，腾出空间。
	c.evictExpiredLocked()
	for len(c.entries) > c.maxSize {
		// 挑选最该淘汰的条目：有到期时间的选最早到期的，否则随便挑一个。
		var victim string
		var victimExpiry time.Time
		found := false
		for key, entry := range c.entries {
			if !found || (entry.ExpiresAt.IsZero() && !victimExpiry.IsZero()) {
				victim = key
				victimExpiry = entry.ExpiresAt
				found = true
				continue
			}
			if entry.ExpiresAt.IsZero() {
				continue
			}
			if !victimExpiry.IsZero() && entry.ExpiresAt.Before(victimExpiry) {
				victim = key
				victimExpiry = entry.ExpiresAt
			}
		}
		if !found {
			break
		}
		delete(c.entries, victim)
	}
}

// Start 启动后台过期回收协程，周期性扫描并删除过期条目。
func (c *SampleCache) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		return
	}
	c.running = true
	go c.loop()
}

func (c *SampleCache) loop() {
	defer close(c.doneCh)
	interval := c.interval
	if interval <= 0 {
		interval = cacheSweepInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.EvictExpired()
		}
	}
}

// Stop 通知后台回收协程退出并等待其结束。
func (c *SampleCache) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	c.running = false
	close(c.stopCh)
	c.mu.Unlock()
	<-c.doneCh
}
