package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// handleRecords 处理记录列表与创建。
func (app *OpsApp) handleRecords(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		q := OpsQuery{
			Subject:  r.URL.Query().Get("subject"),
			Status:   OpsStatus(r.URL.Query().Get("status")),
			Priority: OpsPriority(r.URL.Query().Get("priority")),
			Owner:    r.URL.Query().Get("owner"),
			Page:     atoiSafe(r.URL.Query().Get("page")),
			PageSize: atoiSafe(r.URL.Query().Get("page_size")),
		}
		page, err := app.service.Search(r.Context(), q)
		if err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusOK, page)
	case http.MethodPost:
		var record OpsRecord
		if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if record.Labels == nil {
			record.Labels = map[string]string{}
		}
		record.Labels["channel"] = "web"
		created, err := app.service.Create(r.Context(), record)
		if err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusCreated, created)
	default:
		writeOpsMethodNotAllowed(w)
	}
}

// handleRecord 处理单条记录的查询、状态流转与审计。
func (app *OpsApp) handleRecord(w http.ResponseWriter, r *http.Request) {
	id := opsPathID(r.URL.Path, "/api/ops/records/")
	if id == "" {
		writeOpsRouteNotFound(w)
		return
	}
	if strings.HasSuffix(id, "/audit") {
		if r.Method != http.MethodGet {
			writeOpsMethodNotAllowed(w)
			return
		}
		recordID := strings.TrimSuffix(id, "/audit")
		events := app.service.Audit(recordID)
		opsJSON(w, http.StatusOK, map[string]any{"events": events})
		return
	}
	if strings.HasSuffix(id, "/transition") {
		if r.Method != http.MethodPost {
			writeOpsMethodNotAllowed(w)
			return
		}
		recordID := strings.TrimSuffix(id, "/transition")
		var body struct {
			Target   OpsStatus `json:"target"`
			Expected int       `json:"expected"`
			Actor    string    `json:"actor"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		record, err := app.service.Transition(r.Context(), recordID, body.Expected, body.Target, body.Actor)
		if err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusOK, record)
		return
	}
	switch r.Method {
	case http.MethodGet:
		record, err := app.service.Get(r.Context(), id)
		if err != nil {
			writeOpsError(w, err)
			return
		}
		opsJSON(w, http.StatusOK, record)
	default:
		writeOpsMethodNotAllowed(w)
	}
}

func (app *OpsApp) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, app.service.Snapshot())
}
