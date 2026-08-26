package main

import (
	"net/http"
)

// OpsApp 聚合运维域的全部业务组件，供 HTTP 路由使用。
type OpsApp struct {
	service   *OpsService
	telemetry *TelemetryAggregator
	dosing    *DosingScheduler
	cache     *SampleCache
	alerts    *AlertManager
	sweeper   *OpsSweeper
	duty      *DutyTracker
}

func newOpsApp(seed []OpsRecord) *OpsApp {
	service := newOpsService(seed)
	return &OpsApp{
		service:   service,
		telemetry: newTelemetryAggregator(256),
		dosing:    newDosingScheduler(newOpsClock()),
		cache:     newSampleCache(500, newOpsClock()),
		alerts:    newAlertManager(newOpsClock()),
		sweeper:   newOpsSweeper(service.store, newOpsClock()),
		duty:      newDutyTracker("day-shift", newOpsClock()),
	}
}

func (app *OpsApp) registerOpsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/ops/records", app.handleRecords)
	mux.HandleFunc("/api/ops/records/", app.handleRecord)
	mux.HandleFunc("/api/ops/snapshot", app.handleSnapshot)
	mux.HandleFunc("/api/ops/telemetry", app.handleTelemetry)
	mux.HandleFunc("/api/ops/telemetry/", app.handleTelemetryUnit)
	mux.HandleFunc("/api/ops/dosing/plans", app.handleDosingPlans)
	mux.HandleFunc("/api/ops/dosing/plans/", app.handleDosingPlan)
	mux.HandleFunc("/api/ops/dosing/logs", app.handleDosingLogs)
	mux.HandleFunc("/api/ops/cache/stats", app.handleCacheStats)
	mux.HandleFunc("/api/ops/cache/evict", app.handleCacheEvict)
	mux.HandleFunc("/api/ops/cache/", app.handleCacheKey)
	mux.HandleFunc("/api/ops/alerts/rules", app.handleAlertRules)
	mux.HandleFunc("/api/ops/alerts/evaluate", app.handleAlertEvaluate)
	mux.HandleFunc("/api/ops/alerts/active-count", app.handleAlertActiveCount)
	mux.HandleFunc("/api/ops/alerts/", app.handleAlert)
	mux.HandleFunc("/api/ops/alerts", app.handleAlerts)
	mux.HandleFunc("/api/ops/export/audit.csv", app.handleExportAudit)
	mux.HandleFunc("/api/ops/report", app.handleReport)
	mux.HandleFunc("/api/ops/sweeper/stats", app.handleSweeperStats)
	mux.HandleFunc("/api/ops/sweeper/run", app.handleSweeperRun)
	mux.HandleFunc("/api/ops/duty/heartbeat", app.handleDutyHeartbeat)
}

// writeOpsError 把业务错误映射为 HTTP 状态码与错误体。
func writeOpsError(w http.ResponseWriter, err error) {
	code := opsCode(err)
	switch code {
	case "not_found":
		opsJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case "conflict":
		opsJSON(w, http.StatusConflict, map[string]string{"error": "conflict"})
	case "invalid":
		opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
	case "transition":
		opsJSON(w, http.StatusConflict, map[string]string{"error": "invalid transition"})
	case "policy":
		opsJSON(w, http.StatusForbidden, map[string]string{"error": "policy rejected"})
	case "cancelled":
		opsJSON(w, http.StatusConflict, map[string]string{"error": "plan was cancelled"})
	default:
		opsJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func writeOpsMethodNotAllowed(w http.ResponseWriter) {
	opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func writeOpsRouteNotFound(w http.ResponseWriter) {
	opsJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
}

func atoiSafe(value string) int {
	n := 0
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
