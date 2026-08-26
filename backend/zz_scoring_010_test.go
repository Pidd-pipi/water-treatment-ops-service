package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestSweeperStopIdempotent(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newOpsSweeper(newOpsStore(nil), clock)
	s.Start()
	s.Stop()
	s.Stop() // 第二次 Stop 不应 panic
}

func TestSweeperRestartAfterStop(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	store := newOpsStore(nil)
	s := newOpsSweeper(store, clock)
	s.Start()
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	s.Start()
	// 重启后应能继续跑清理轮次
	deadline := time.Now().Add(3 * time.Second)
	for {
		if stats := s.Stats(); stats.Rounds > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("重启后清理协程未继续运行，Rounds=0")
		}
		time.Sleep(50 * time.Millisecond)
	}
	s.Stop()
}

func TestSweeperStopWaitsGoroutine(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newOpsSweeper(newOpsStore(nil), clock)
	base := runtime.NumGoroutine()
	s.Start()
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base {
		if time.Now().After(deadline) {
			t.Fatalf("Stop 后清理协程未回收，goroutine=%d base=%d", runtime.NumGoroutine(), base)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSweeperRunClosesStaleRecords(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	stale := OpsRecord{
		ID: "stale-1", Subject: "滞留工单", Owner: "op", Status: OpsStatusActive, Priority: OpsPriorityNormal,
		UpdatedAt: time.Now().Add(-25 * time.Hour).UTC().Format(time.RFC3339Nano),
	}
	if err := app.service.store.Put(context.Background(), stale); err != nil {
		t.Fatalf("seed: %v", err)
	}
	resp, err := http.Post(ts.URL+"/api/ops/sweeper/run", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	record, err := app.service.Get(context.Background(), "stale-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if record.Status != OpsStatusClosed {
		t.Fatalf("手动清理后滞留记录未关闭: %s", record.Status)
	}
}

func TestSweeperStatsNoSideEffect(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	stale := OpsRecord{
		ID: "stale-2", Subject: "滞留工单2", Owner: "op", Status: OpsStatusActive, Priority: OpsPriorityNormal,
		UpdatedAt: time.Now().Add(-25 * time.Hour).UTC().Format(time.RFC3339Nano),
	}
	if err := app.service.store.Put(context.Background(), stale); err != nil {
		t.Fatalf("seed: %v", err)
	}
	resp, err := http.Get(ts.URL + "/api/ops/sweeper/stats")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	record, err := app.service.Get(context.Background(), "stale-2")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if record.Status == OpsStatusClosed {
		t.Fatalf("读取统计不应触发清理副作用")
	}
}

func TestSweeperConcurrentStartStop(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newOpsSweeper(newOpsStore(nil), clock)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 3; j++ {
				s.Start()
				s.Stop()
			}
		}()
	}
	close(start)
	wg.Wait()
	// 收尾：确保已停止
	s.Stop()
}
