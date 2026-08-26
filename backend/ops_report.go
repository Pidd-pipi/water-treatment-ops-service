package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// OpsReport 是运维日报的统计结果。
type OpsReport struct {
	Domain      string            `json:"domain"`
	GeneratedAt string            `json:"generated_at"`
	Total       int               `json:"total"`
	ByStatus    map[OpsStatus]int `json:"by_status"`
	EventCount  int               `json:"event_count"`
	Summary     string            `json:"summary"`
}

// buildOpsReport 基于仓储快照与审计事件生成日报。
func buildOpsReport(store *OpsStore, audit *OpsAudit, clock OpsClock, day time.Time) OpsReport {
	items, _ := store.List(context.Background())
	byStatus := make(map[OpsStatus]int)
	for _, item := range items {
		byStatus[item.Status]++
	}
	events := audit.Since(day)
	lines := make([]string, 0, len(byStatus)+1)
	for status, count := range byStatus {
		lines = append(lines, fmt.Sprintf("%s:%d", status, count))
	}
	summary := strings.Join(lines, ", ")
	if summary == "" {
		summary = "no activity"
	}
	return OpsReport{
		Domain:      opsDomainName,
		GeneratedAt: clock.Stamp(),
		Total:       len(items),
		ByStatus:    byStatus,
		EventCount:  len(events),
		Summary:     summary,
	}
}
