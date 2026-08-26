package main

import (
	"net/http"
)

// handleExportAudit 导出最近 500 条审计事件为 CSV。
func (app *OpsApp) handleExportAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	csv, err := exportAuditCSV(app.service.audit, 500)
	if err != nil {
		writeOpsError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="audit.csv"`)
	_, _ = w.Write([]byte(csv))
}
