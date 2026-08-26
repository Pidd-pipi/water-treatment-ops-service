package main

import (
	"encoding/json"
	"net/http"
)

// handleAlertRules 处理告警规则列表与创建。
func (app *OpsApp) handleAlertRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		opsJSON(w, http.StatusOK, map[string]any{"rules": app.alerts.Rules()})
	case http.MethodPost:
		var rule AlertRule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if err := app.alerts.AddRule(rule); err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusCreated, rule)
	default:
		writeOpsMethodNotAllowed(w)
	}
}

// handleAlertEvaluate 用一组单元指标快照评估规则。
func (app *OpsApp) handleAlertEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeOpsMethodNotAllowed(w)
		return
	}
	var body struct {
		Units map[string]map[string]MetricAgg `json:"units"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	produced := app.alerts.Evaluate(body.Units)
	opsJSON(w, http.StatusOK, map[string]any{"produced": produced})
}

// handleAlerts 返回全部告警。
func (app *OpsApp) handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, map[string]any{"alerts": app.alerts.List()})
}

// handleAlertActiveCount 返回未确认告警数量。
func (app *OpsApp) handleAlertActiveCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, map[string]any{"active": app.alerts.ActiveCount()})
}

// handleAlert 处理单条告警的确认。
func (app *OpsApp) handleAlert(w http.ResponseWriter, r *http.Request) {
	id := opsPathID(r.URL.Path, "/api/ops/alerts/")
	if id == "" {
		writeOpsRouteNotFound(w)
		return
	}
	if r.Method != http.MethodPost {
		writeOpsMethodNotAllowed(w)
		return
	}
	if err := app.alerts.Acknowledge(id); err != nil {
		writeOpsError(w, err)
		return
	}
	opsJSON(w, http.StatusOK, map[string]string{"status": "acked"})
}
