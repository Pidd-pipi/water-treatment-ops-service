package main

import "net/http"

// handleDutyHeartbeat 返回值班心跳状态。
func (app *OpsApp) handleDutyHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, app.duty.Heartbeat())
}
