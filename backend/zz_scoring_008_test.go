package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCacheEvictsExpiredOnAccess(t *testing.T) {
	base := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	current := base
	clock := OpsClock{NowFunc: func() time.Time { return current }}
	c := newSampleCache(10, clock)
	c.Set("k1", "v1", time.Second)
	current = base.Add(5 * time.Second)
	if value, ok := c.Get("k1"); ok {
		t.Fatalf("过期条目仍返回旧值 %q", value)
	}
	if c.Size() != 0 {
		t.Fatalf("过期条目访问后未被清除，Size=%d", c.Size())
	}
}

func TestCacheBoundedByMaxSize(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	c := newSampleCache(3, clock)
	for i := 0; i < 5; i++ {
		c.Set("key-"+string(rune('a'+i)), "v", 0)
	}
	if c.Size() > 3 {
		t.Fatalf("缓存超过上限: Size=%d (max=3)", c.Size())
	}
}

func TestCacheEvictExpiredAll(t *testing.T) {
	base := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	current := base
	clock := OpsClock{NowFunc: func() time.Time { return current }}
	c := newSampleCache(10, clock)
	c.Set("a", "1", time.Second)
	c.Set("b", "2", time.Second)
	c.Set("c", "3", time.Second)
	current = base.Add(10 * time.Second)
	removed := c.EvictExpired()
	if removed != 3 {
		t.Fatalf("EvictExpired 应清理 3 条，实际 %d", removed)
	}
	if c.Size() != 0 {
		t.Fatalf("过期条目未被真正删除，Size=%d", c.Size())
	}
}

func TestCacheEvictHTTP(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	put := func(key string) {
		body := strings.NewReader(`{"value":"v","ttl_seconds":1}`)
		req, _ := http.NewRequest("PUT", ts.URL+"/api/ops/cache/"+key, body)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	put("k1")
	put("k2")
	// 等条目过期后手动触发回收
	time.Sleep(1500 * time.Millisecond)
	resp, err := http.Post(ts.URL+"/api/ops/cache/evict", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if stats := app.cache.Stats(); stats.Size != 0 {
		t.Fatalf("evict 后缓存仍有 %d 条，过期条目未清理", stats.Size)
	}
}

func TestCacheGetMissAfterTTL(t *testing.T) {
	base := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	current := base
	clock := OpsClock{NowFunc: func() time.Time { return current }}
	c := newSampleCache(10, clock)
	c.Set("k", "v", time.Second)
	current = base.Add(2 * time.Second)
	if _, ok := c.Get("k"); ok {
		t.Fatalf("过期后仍命中")
	}
}
