package main

import (
	"context"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestOpsDelayCancelPropagation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := opsDelay(ctx, 3*time.Second)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("取消后 opsDelay 仍返回 nil")
	}
	if elapsed > 2*time.Second {
		t.Fatalf("opsDelay 未响应取消，耗时 %v", elapsed)
	}
}

func TestDosingApplyHonorsCancel(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newDosingScheduler(clock)
	plan, err := s.AddPlan(DosingPlan{UnitID: "U-01", Chemical: "PAC", DoseML: 5, Interval: time.Hour})
	if err != nil {
		t.Fatalf("add plan: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.Apply(ctx, plan.ID)
	if err == nil {
		t.Fatalf("取消后 Apply 仍成功")
	}
	if len(s.Logs()) != 0 {
		t.Fatalf("取消后仍记录了投加日志")
	}
}

func TestDosingRunStopsOnCancel(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newDosingScheduler(clock)
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx)
		close(done)
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Run 未在取消后退出，调度协程泄漏")
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base+1 {
		if time.Now().After(deadline) {
			t.Fatalf("调度协程未回收")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDosingApplyHTTPHonorsCancel(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	plan, err := app.dosing.AddPlan(DosingPlan{UnitID: "U-01", Chemical: "PAC", DoseML: 5, Interval: time.Hour})
	if err != nil {
		t.Fatalf("add plan: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/ops/dosing/plans/"+plan.ID+"/apply", nil)
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	app.handleDosingPlan(rec, req)
	if rec.Code != 500 {
		t.Fatalf("取消请求仍返回 %d，期望 500 中断", rec.Code)
	}
	if len(app.dosing.Logs()) != 0 {
		t.Fatalf("取消请求仍执行了投加")
	}
}
