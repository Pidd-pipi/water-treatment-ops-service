package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAckMissingAlertReturnsError(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	m := newAlertManager(clock)
	if err := m.AddRule(AlertRule{Code: "T1", Metric: "turbidity", Threshold: 5, Above: true, Severity: OpsPriorityHigh, Cooldown: time.Minute}); err != nil {
		t.Fatalf("add rule: %v", err)
	}
	produced := m.Evaluate(map[string]map[string]MetricAgg{
		"U-01": {"turbidity": {Latest: 7}},
	})
	if len(produced) != 1 {
		t.Fatalf("expected 1 alert")
	}
	if err := m.Acknowledge("alert-does-not-exist"); err == nil {
		t.Fatalf("确认不存在的告警应返回错误，实际返回成功")
	}
}

func TestAcknowledgeOnlyTarget(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	m := newAlertManager(clock)
	_ = m.AddRule(AlertRule{Code: "T1", Metric: "turbidity", Threshold: 5, Above: true, Severity: OpsPriorityHigh, Cooldown: time.Minute})
	first := m.Evaluate(map[string]map[string]MetricAgg{"U-01": {"turbidity": {Latest: 7}}})[0]
	second := m.Evaluate(map[string]map[string]MetricAgg{"U-02": {"turbidity": {Latest: 8}}})[0]
	if err := m.Acknowledge(second.ID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	for _, alert := range m.List() {
		if alert.ID == second.ID && !alert.Acked {
			t.Fatalf("目标告警 %s 未被确认", alert.ID)
		}
		if alert.ID == first.ID && alert.Acked {
			t.Fatalf("非目标告警 %s 被误确认", alert.ID)
		}
	}
}

func TestAddRuleRejectsInvalid(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	m := newAlertManager(clock)
	if err := m.AddRule(AlertRule{Code: "", Metric: "turbidity"}); err == nil {
		t.Fatalf("空 code 的规则应被拒绝")
	}
	if err := m.AddRule(AlertRule{Code: "OK", Metric: ""}); err == nil {
		t.Fatalf("空 metric 的规则应被拒绝")
	}
}

func TestAlertAckHTTPNotFound(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/api/ops/alerts/missing-alert-id/ack", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("确认不存在告警返回 %d，期望 404", resp.StatusCode)
	}
}
