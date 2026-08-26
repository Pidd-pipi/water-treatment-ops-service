package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeInitializesLabels(t *testing.T) {
	record := normalizeOpsRecord(OpsRecord{ID: "r1", Subject: "巡检", Owner: "op"})
	if record.Labels == nil {
		t.Fatalf("normalize 后 Labels 仍为 nil，后续写入会 panic")
	}
	record.Labels["site"] = "plant-a"
}

func TestMergeLabelsNilSafe(t *testing.T) {
	record := OpsRecord{ID: "r2", Subject: "测试", Owner: "op", Labels: nil}
	merged := MergeLabels(record, map[string]string{"channel": "web"})
	if merged.Labels == nil || merged.Labels["channel"] != "web" {
		t.Fatalf("MergeLabels 对 nil Labels 不安全: %+v", merged.Labels)
	}
	// 不修改入参
	if record.Labels != nil {
		t.Fatalf("MergeLabels 修改了入参")
	}
}

func TestCreateServiceNilLabelsSafe(t *testing.T) {
	svc := newOpsService(nil)
	record, err := svc.Create(context.Background(), OpsRecord{ID: "r3", Subject: "无标签创建", Owner: "op", Priority: OpsPriorityNormal})
	if err != nil {
		t.Fatalf("create with nil labels: %v", err)
	}
	if record.Labels == nil {
		t.Fatalf("created record Labels 为 nil")
	}
	if record.Labels["site"] != "default-site" {
		t.Fatalf("缺少默认 site 标签: %+v", record.Labels)
	}
}

func TestCreateRecordWithNilLabelsHTTP(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/api/ops/records", "application/json", strings.NewReader(`{"id":"r4","subject":"无标签 HTTP 创建","owner":"op","status":"queued","priority":"normal"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("无标签创建返回 %d，期望 201", resp.StatusCode)
	}
}

func TestCreateWithLabelsNoPanic(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/api/ops/records", "application/json", strings.NewReader(`{"id":"r5","subject":"带标签创建","owner":"op","status":"queued","priority":"normal","labels":{"site":"plant-a"}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("带标签创建返回 %d，期望 201", resp.StatusCode)
	}
}
