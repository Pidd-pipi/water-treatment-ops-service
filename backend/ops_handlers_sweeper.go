package main

import (
	"net/http"
)

// handleSweeperStats 返回后台清理任务统计。
func (app *OpsApp) handleSweeperStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	app.sweeper.sweepOnce()
	opsJSON(w, http.StatusOK, app.sweeper.Stats())
}

// handleSweeperRun 手动触发一轮清理。
func (app *OpsApp) handleSweeperRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, app.sweeper.Stats())
}
