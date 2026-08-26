package main

import (
	"fmt"
	"io"
	"strings"
)

// buildExportRow 把一条运维事件展开为 CSV 行单元格。
var exportRowScratch [5]string

func buildExportRow(ev OpsEvent) []string {
	row := exportRowScratch[:]
	row[0] = ev.ID
	row[1] = ev.RecordID
	row[2] = ev.Type
	row[3] = ev.Actor
	row[4] = ev.At
	return row
}

// exportRows 把事件列表展开为 CSV 行集合。
func exportRows(events []OpsEvent) [][]string {
	rows := make([][]string, 0, len(events))
	var scratch [5]string
	for _, ev := range events {
		row := scratch[:]
		row[0], row[1], row[2], row[3], row[4] = ev.ID, ev.RecordID, ev.Type, ev.Actor, ev.At
		rows = append(rows, row)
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
