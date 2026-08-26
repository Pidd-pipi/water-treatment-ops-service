package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExportRowsNoAliasing(t *testing.T) {
	events := []OpsEvent{
		{ID: "evt-1", RecordID: "r1", Type: "created", Actor: "zhang", At: "2026-08-26T01:00:00Z"},
		{ID: "evt-2", RecordID: "r2", Type: "status_changed", Actor: "li", At: "2026-08-26T02:00:00Z"},
		{ID: "evt-3", RecordID: "r3", Type: "closed", Actor: "wang", At: "2026-08-26T03:00:00Z"},
	}
	rows := exportRows(events)
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	if rows[0][0] != "evt-1" || rows[1][0] != "evt-2" || rows[2][0] != "evt-3" {
		t.Fatalf("rows 共享底层数组被覆盖: %v %v %v", rows[0], rows[1], rows[2])
	}
	if rows[0][1] != "r1" || rows[0][2] != "created" || rows[0][3] != "zhang" {
		t.Fatalf("第一行内容被污染: %v", rows[0])
	}
}

func TestExportAuditCSVMultipleRows(t *testing.T) {
	audit := newOpsAudit()
	audit.Add("r1", "created", "zhang")
	audit.Add("r2", "status_changed", "li")
	audit.Add("r3", "closed", "wang")
	csv, err := exportAuditCSV(audit, 100)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %s", len(lines), csv)
	}
	if !strings.Contains(lines[0], "r1,created,zhang") {
		t.Fatalf("first line corrupted: %s", lines[0])
	}
	if !strings.Contains(lines[1], "r2,status_changed,li") {
		t.Fatalf("second line corrupted: %s", lines[1])
	}
	if strings.TrimSpace(lines[0]) == strings.TrimSpace(lines[2]) {
		t.Fatalf("lines alias each other: %q", csv)
	}
}

func TestSearchLastPageNoPanic(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/ops/records?page=100&page_size=25")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("越界分页返回 %d，期望 200 空页", resp.StatusCode)
	}
}

func TestOpsClonePageIndependent(t *testing.T) {
	page := OpsPage{Items: []OpsRecord{{ID: "a", Subject: "A"}, {ID: "b", Subject: "B"}}, Page: 1, PageSize: 10, Total: 2}
	cloned := opsClonePage(page)
	cloned.Items[0].ID = "mutated"
	if page.Items[0].ID != "a" {
		t.Fatalf("opsClonePage 返回共享底层数组，原分页被污染: %v", page.Items[0])
	}
}

func TestOpsBoundsClampsEnd(t *testing.T) {
	start, end := opsBounds(3, 1, 25)
	if start != 0 || end != 3 {
		t.Fatalf("opsBounds(3,1,25) = (%d,%d)，期望 (0,3)", start, end)
	}
	start, end = opsBounds(3, 100, 25)
	if end > 3 {
		t.Fatalf("opsBounds end 未收敛: (%d,%d)", start, end)
	}
}

func TestSearchContextStillWorks(t *testing.T) {
	svc := newOpsService(seedOpsRecords())
	page, err := svc.Search(context.Background(), OpsQuery{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if page.Total != 3 || len(page.Items) != 2 {
		t.Fatalf("unexpected page: %+v", page)
	}
}
