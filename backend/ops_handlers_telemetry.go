package main

import (
	"encoding/json"
	"net/http"
)

// handleTelemetry 处理遥测读数上报与全量快照查询。
func (app *OpsApp) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var reading TelemetryReading
		if err := json.NewDecoder(r.Body).Decode(&reading); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if reading.UnitID == "" || reading.Metric == "" {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "unit_id and metric are required"})
			return
		}
		if err := app.telemetry.Ingest(r.Context(), reading); err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
	case http.MethodGet:
		snapshot := make(map[string]map[string]MetricAgg, len(app.telemetry.agg))
		for unit, byMetric := range app.telemetry.agg {
			copied := make(map[string]MetricAgg, len(byMetric))
			for metric, agg := range byMetric {
				copied[metric] = *agg
			}
			snapshot[unit] = copied
		}
		opsJSON(w, http.StatusOK, map[string]any{"units": snapshot})
	default:
		writeOpsMethodNotAllowed(w)
	}
}

// handleTelemetryUnit 查询单个处理单元的指标聚合。
func (app *OpsApp) handleTelemetryUnit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	unitID := opsPathID(r.URL.Path, "/api/ops/telemetry/")
	if unitID == "" {
		writeOpsRouteNotFound(w)
		return
	}
	snapshot, ok := app.telemetry.UnitSnapshot(unitID)
	if !ok {
		opsJSON(w, http.StatusNotFound, map[string]string{"error": "unit not found"})
		return
	}
	opsJSON(w, http.StatusOK, map[string]any{"unit_id": unitID, "metrics": snapshot})
}
