package main

import (
	"context"
	"encoding/json"
	"net/http"
)

// handleDosingPlans 处理加药计划列表与创建。
func (app *OpsApp) handleDosingPlans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		opsJSON(w, http.StatusOK, map[string]any{"plans": app.dosing.Plans()})
	case http.MethodPost:
		var plan DosingPlan
		if err := json.NewDecoder(r.Body).Decode(&plan); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		created, err := app.dosing.AddPlan(plan)
		if err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusCreated, created)
	default:
		writeOpsMethodNotAllowed(w)
	}
}

// handleDosingPlan 处理单条计划的立即执行。
func (app *OpsApp) handleDosingPlan(w http.ResponseWriter, r *http.Request) {
	planID := opsPathID(r.URL.Path, "/api/ops/dosing/plans/")
	if planID == "" {
		writeOpsRouteNotFound(w)
		return
	}
	if r.Method != http.MethodPost {
		writeOpsMethodNotAllowed(w)
		return
	}
	log, err := app.dosing.Apply(context.Background(), planID)
	if err != nil {
		writeOpsError(w, err)
		return
	}
	opsJSON(w, http.StatusOK, log)
}

// handleDosingLogs 返回加药执行日志。
func (app *OpsApp) handleDosingLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, map[string]any{"logs": app.dosing.Logs()})
}
