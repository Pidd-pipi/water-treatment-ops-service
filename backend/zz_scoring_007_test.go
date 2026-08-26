package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpsResumePausedRecord(t *testing.T) {
	m := newOpsStateMachine()
	if err := m.Move(OpsStatusPaused, OpsStatusActive, "resume"); err != nil {
		t.Fatalf("paused 恢复 active 被拒: %v", err)
	}
	if !m.CanMove(OpsStatusPaused, OpsStatusActive) {
		t.Fatalf("paused -> active 应为合法迁移")
	}
}

func TestOpsCloseActiveRecord(t *testing.T) {
	m := newOpsStateMachine()
	if err := m.Move(OpsStatusActive, OpsStatusClosed, "close"); err != nil {
		t.Fatalf("active 关闭被拒: %v", err)
	}
	if !m.CanMove(OpsStatusActive, OpsStatusClosed) {
		t.Fatalf("active -> closed 应为合法迁移")
	}
}

func TestOpsStateMachineHistoryClean(t *testing.T) {
	m := newOpsStateMachine()
	if err := m.Move(OpsStatusQueued, OpsStatusActive, "start"); err != nil {
		t.Fatalf("queued -> active 被拒: %v", err)
	}
	history := m.History()
	if len(history) != 1 {
		t.Fatalf("一次迁移应只记录一条历史，实际 %d 条: %+v", len(history), history)
	}
	if history[0].From != OpsStatusQueued || history[0].To != OpsStatusActive {
		t.Fatalf("历史记录内容错误: %+v", history[0])
	}
}

func TestTankBackwashFromFiltering(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	// U-02 先进入 filtering
	if code := postMode(ts.URL, "U-02", "filtering"); code != http.StatusOK {
		t.Fatalf("进入 filtering 失败: %d", code)
	}
	// filtering -> backwash 应放行
	if code := postMode(ts.URL, "U-02", "backwash"); code != http.StatusOK {
		t.Fatalf("filtering -> backwash 被拒: %d", code)
	}
}

func TestTankReturnToStandby(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	if code := postMode(ts.URL, "U-02", "filtering"); code != http.StatusOK {
		t.Fatalf("进入 filtering 失败: %d", code)
	}
	if code := postMode(ts.URL, "U-02", "backwash"); code != http.StatusOK {
		t.Fatalf("filtering -> backwash 被拒: %d", code)
	}
	// 反冲洗结束应能回到 standby
	if code := postMode(ts.URL, "U-02", "standby"); code != http.StatusOK {
		t.Fatalf("backwash -> standby 被拒: %d", code)
	}
}

func postMode(baseURL, id, mode string) int {
	resp, err := http.Post(baseURL+"/api/tanks/"+id+"/mode", "application/json", strings.NewReader(`{"mode":"`+mode+`"}`))
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestOpsSelfTransitionAllowed(t *testing.T) {
	m := newOpsStateMachine()
	if err := m.Move(OpsStatusActive, OpsStatusActive, "noop"); err != nil {
		t.Fatalf("自迁移被拒: %v", err)
	}
}

func TestOpsCanMoveSelfAllowed(t *testing.T) {
	m := newOpsStateMachine()
	if !m.CanMove(OpsStatusActive, OpsStatusActive) {
		t.Fatalf("CanMove 应允许自迁移")
	}
}
