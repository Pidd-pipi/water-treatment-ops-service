package main

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestDutyStopReleasesGoroutine(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	d := newDutyTracker("day-shift", clock)
	base := runtime.NumGoroutine()
	d.Start()
	// 等心跳建立
	deadline := time.Now().Add(2 * time.Second)
	for {
		if hb := d.Heartbeat(); hb.OnDuty {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("心跳未建立")
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.Stop()
	waitDeadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base {
		if time.Now().After(waitDeadline) {
			t.Fatalf("Stop 后心跳协程未回收，goroutine=%d base=%d", runtime.NumGoroutine(), base)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDutyHeartbeatFreezesAfterStop(t *testing.T) {
	clock := OpsClock{NowFunc: time.Now}
	d := newDutyTracker("day-shift", clock)
	d.Start()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if hb := d.Heartbeat(); hb.OnDuty {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("心跳未建立")
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.Stop()
	time.Sleep(1200 * time.Millisecond)
	first := d.Heartbeat()
	time.Sleep(200 * time.Millisecond)
	second := d.Heartbeat()
	if first.LastSeen != second.LastSeen {
		t.Fatalf("Stop 后心跳仍在刷新: %q -> %q", first.LastSeen, second.LastSeen)
	}
}

func TestDutyDoubleStartNoLeak(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	d := newDutyTracker("day-shift", clock)
	base := runtime.NumGoroutine()
	d.Start()
	d.Start()
	d.Stop()
	waitDeadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base {
		if time.Now().After(waitDeadline) {
			t.Fatalf("双重 Start 后协程泄漏，goroutine=%d base=%d", runtime.NumGoroutine(), base)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestBackgroundShutdownStopsDuty(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	base := runtime.NumGoroutine()
	cancel := startOpsBackground(app)
	time.Sleep(100 * time.Millisecond)
	stopOpsBackground(app, cancel, 50*time.Millisecond)
	waitDeadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base {
		if time.Now().After(waitDeadline) {
			t.Fatalf("服务收口后心跳协程未停止，goroutine=%d base=%d", runtime.NumGoroutine(), base)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDutyHeartbeatHTTPFreezesAfterStop(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	cancel := startOpsBackground(app)
	defer stopOpsBackground(app, cancel, 50*time.Millisecond)
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	getLastSeen := func() string {
		resp, err := http.Get(ts.URL + "/api/ops/duty/heartbeat")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("heartbeat 返回 %d", resp.StatusCode)
		}
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		raw := string(body[:n])
		idx := indexOf(raw, "last_seen")
		if idx < 0 {
			t.Fatalf("heartbeat 响应缺少 last_seen: %s", raw)
		}
		start := idx + len("\"last_seen\":\"")
		end := indexOf(raw[start:], "\"")
		if end < 0 {
			t.Fatalf("heartbeat last_seen 解析失败: %s", raw)
		}
		return raw[start : start+end]
	}
	// 等心跳建立
	deadline := time.Now().Add(2 * time.Second)
	for {
		hb := getLastSeen()
		if hb != "" && hb != "0001-01-01T00:00:00Z" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("心跳未建立")
		}
		time.Sleep(20 * time.Millisecond)
	}
	app.duty.Stop()
	time.Sleep(1200 * time.Millisecond)
	first := getLastSeen()
	time.Sleep(200 * time.Millisecond)
	second := getLastSeen()
	if first != second {
		t.Fatalf("Stop 后心跳仍在刷新: %q -> %q", first, second)
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
