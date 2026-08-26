package main

import (
	"fmt"
	"io"
	"strings"
)

// buildExportRow 把一条运维事件展开为 CSV 行单元格。
// 每次返回独立的切片，避免多行复用同一底层数组导致内容被覆盖。
func buildExportRow(ev OpsEvent) []string {
	row := make([]string, 5)
	row[0], row[1], row[2], row[3], row[4] = ev.ID, ev.RecordID, ev.Type, ev.Actor, ev.At
	return row
}

// exportRows 把事件列表展开为 CSV 行集合，每行拥有独立的单元格缓冲。
func exportRows(events []OpsEvent) [][]string {
	rows := make([][]string, 0, len(events))
	for _, ev := range events {
		rows = append(rows, buildExportRow(ev))
	}
	return rows
}

// writeCSV 按 CSV 规则写出单元格（含逗号与引号转义）。
func writeCSV(w io.Writer, rows [][]string) error {
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			if strings.ContainsAny(cell, ",\"\n") {
				cells[i] = "\"" + strings.ReplaceAll(cell, "\"", "\"\"") + "\""
			} else {
				cells[i] = cell
			}
		}
		if _, err := io.WriteString(w, strings.Join(cells, ",")+"\n"); err != nil {
			return fmt.Errorf("%w: write csv row", err)
		}
	}
	return nil
}

// exportAuditCSV 导出审计事件的 CSV 文本。
func exportAuditCSV(audit *OpsAudit, limit int) (string, error) {
	if limit < 1 {
		limit = 500
	}
	events := audit.LatestN(limit)
	rows := exportRows(events)
	var buf strings.Builder
	if err := writeCSV(&buf, rows); err != nil {
		return "", err
	}
	return buf.String(), nil
}
