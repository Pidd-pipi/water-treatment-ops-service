package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestOpsServiceCreateAndSearchBaseline(t *testing.T) {
	svc := newOpsService(nil)
	record, err := svc.Create(context.Background(), OpsRecord{
		ID: "op-t1", Subject: " 巡检 一 线 ", Owner: "test", Status: OpsStatusActive,
		Priority: OpsPriorityHigh, Labels: map[string]string{"site": "plant-a"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if record.Revision != 1 || record.Subject != "巡检 一 线" {
		t.Fatalf("normalize failed: %+v", record)
	}
	page, err := svc.Search(context.Background(), OpsQuery{Owner: "test"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("search total=%d items=%d", page.Total, len(page.Items))
	}
}

func TestOpsTransitionBaseline(t *testing.T) {
	svc := newOpsService(seedOpsRecords())
	record, err := svc.Transition(context.Background(), "op-002", 1, OpsStatusActive, "li")
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if record.Status != OpsStatusActive || record.Revision != 2 {
		t.Fatalf("unexpected record: %+v", record)
	}
	if _, err := svc.Transition(context.Background(), "op-002", 1, OpsStatusClosed, "li"); err == nil {
		t.Fatalf("expected revision conflict")
	}
}

func TestTelemetryAggregatorBaseline(t *testing.T) {
	agg := newTelemetryAggregator(8)
	agg.Start()
	defer agg.Stop()
	for i := 0; i < 5; i++ {
		if err := agg.Ingest(context.Background(), TelemetryReading{UnitID: "U-01", Metric: "turbidity", Value: float64(i) + 1}); err != nil {
			t.Fatalf("ingest: %v", err)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		snapshot, ok := agg.UnitSnapshot("U-01")
		if ok {
			if agg := snapshot["turbidity"]; agg.Count == 5 && agg.Sum == 15 && agg.Min == 1 && agg.Max == 5 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("aggregation not settled: %+v", snapshot)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDosingSchedulerBaseline(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	s := newDosingScheduler(clock)
	plan, err := s.AddPlan(DosingPlan{UnitID: "U-01", Chemical: "PAC", DoseML: 12.5, Interval: time.Hour})
	if err != nil {
		t.Fatalf("add plan: %v", err)
	}
	if plan.ID == "" || !plan.Enabled {
		t.Fatalf("plan not normalized: %+v", plan)
	}
	log, err := s.Apply(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if log.DoseML != 12.5 || log.UnitID != "U-01" {
		t.Fatalf("bad log: %+v", log)
	}
	if len(s.Logs()) != 1 {
		t.Fatalf("expected 1 log")
	}
}

func TestSampleCacheBaseline(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	c := newSampleCache(10, clock)
	c.Set("k1", "v1", time.Minute)
	if value, ok := c.Get("k1"); !ok || value != "v1" {
		t.Fatalf("cache get failed")
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatalf("unexpected hit")
	}
	stats := c.Stats()
	if stats.Hits != 1 || stats.Misses != 1 {
		t.Fatalf("bad stats: %+v", stats)
	}
}

func TestAlertManagerBaseline(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	m := newAlertManager(clock)
	if err := m.AddRule(AlertRule{Code: "TURB-HIGH", Metric: "turbidity", Threshold: 5, Above: true, Severity: OpsPriorityHigh, Cooldown: time.Minute}); err != nil {
		t.Fatalf("add rule: %v", err)
	}
	produced := m.Evaluate(map[string]map[string]MetricAgg{
		"U-01": {"turbidity": {Count: 1, Sum: 7.2, Min: 7.2, Max: 7.2, Latest: 7.2}},
	})
	if len(produced) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(produced))
	}
	if err := m.Acknowledge(produced[0].ID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	if m.ActiveCount() != 0 {
		t.Fatalf("expected 0 active after ack")
	}
}

func TestExportAuditCSVBaseline(t *testing.T) {
	audit := newOpsAudit()
	audit.Add("op-1", "created", "zhang")
	audit.Add("op-1", "status_changed", "li")
	csv, err := exportAuditCSV(audit, 100)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if !strings.Contains(csv, "op-1,created,zhang") {
		t.Fatalf("csv missing row: %s", csv)
	}
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func TestOpsReportBaseline(t *testing.T) {
	svc := newOpsService(seedOpsRecords())
	clock := svc.clock
	report := buildOpsReport(svc.store, svc.audit, clock, clock.Now())
	if report.Total != 3 || report.ByStatus[OpsStatusActive] != 1 {
		t.Fatalf("bad report: %+v", report)
	}
}

func TestOpsHTTPFlowBaseline(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := newTestServer(app)
	defer ts.Close()

	if status, body := ts.Get("/api/ops/records"); status != 200 || !strings.Contains(body, "op-001") {
		t.Fatalf("list records: %d %s", status, body)
	}
	if status, _ := ts.Post("/api/ops/records", `{"id":"op-h1","subject":"HTTP 测试","owner":"test","status":"queued","priority":"normal","labels":{"site":"plant-a"}}`); status != 201 {
		t.Fatalf("create: %d", status)
	}
	if status, _ := ts.Post("/api/ops/records/op-h1/transition", `{"target":"active","expected":1,"actor":"test"}`); status != 200 {
		t.Fatalf("transition: %d", status)
	}
	if status, _ := ts.Post("/api/ops/telemetry", `{"unit_id":"U-01","metric":"flow","value":3.5}`); status != 202 {
		t.Fatalf("telemetry ingest: %d", status)
	}
	if status, _ := ts.Post("/api/ops/dosing/plans", `{"unit_id":"U-01","chemical":"PAC","dose_ml":5,"interval_seconds":3600}`); status != 201 {
		t.Fatalf("add plan: %d", status)
	}
	if status, _ := ts.Post("/api/ops/alerts/rules", `{"code":"FLOW-HIGH","metric":"flow","threshold":10,"above":true,"severity":"high","cooldown_seconds":60}`); status != 201 {
		t.Fatalf("add rule: %d", status)
	}
	if status, _ := ts.Put("/api/ops/cache/k1", `{"value":"v1","ttl_seconds":60}`); status != 200 {
		t.Fatalf("cache set: %d", status)
	}
	if status, body := ts.Get("/api/ops/cache/k1"); status != 200 || !strings.Contains(body, "v1") {
		t.Fatalf("cache get: %d %s", status, body)
	}
	if status, _ := ts.Get("/api/ops/report"); status != 200 {
		t.Fatalf("report: %d", status)
	}
	if status, _ := ts.Get("/api/ops/export/audit.csv"); status != 200 {
		t.Fatalf("export: %d", status)
	}
}

func TestDutyTrackerBaseline(t *testing.T) {
	clock := OpsClock{NowFunc: func() time.Time { return time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC) }}
	d := newDutyTracker("day-shift", clock)
	d.Start()
	defer d.Stop()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if hb := d.Heartbeat(); hb.OnDuty {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("duty heartbeat not refreshing")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hb := d.Heartbeat(); hb.Team != "day-shift" {
		t.Fatalf("bad team: %+v", hb)
	}
}
