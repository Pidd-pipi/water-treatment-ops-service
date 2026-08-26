package main

import (
	"net/http"
	"time"
)

// handleReport 生成今日运维日报。
func (app *OpsApp) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	now := app.service.clock.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	report := buildOpsReport(app.service.store, app.service.audit, app.service.clock, day)
	opsJSON(w, http.StatusOK, report)
}
