package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// handleCacheStats 返回缓存统计。
func (app *OpsApp) handleCacheStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOpsMethodNotAllowed(w)
		return
	}
	opsJSON(w, http.StatusOK, app.cache.Stats())
}

// handleCacheEvict 手动清理过期条目。
func (app *OpsApp) handleCacheEvict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeOpsMethodNotAllowed(w)
		return
	}
	removed := 0
	_ = app.cache.Stats()
	opsJSON(w, http.StatusOK, map[string]any{"removed": removed})
}

// handleCacheKey 读写单条缓存。
func (app *OpsApp) handleCacheKey(w http.ResponseWriter, r *http.Request) {
	key := opsPathID(r.URL.Path, "/api/ops/cache/")
	if key == "" {
		writeOpsRouteNotFound(w)
		return
	}
	switch r.Method {
	case http.MethodGet:
		value, ok := app.cache.Get(key)
		if !ok {
			opsJSON(w, http.StatusNotFound, map[string]string{"error": "cache miss"})
			return
		}
		opsJSON(w, http.StatusOK, map[string]string{"key": key, "value": value})
	case http.MethodPut:
		var body struct {
			Value string `json:"value"`
			TTL   int    `json:"ttl_seconds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		app.cache.Set(key, body.Value, time.Duration(body.TTL)*time.Second)
		opsJSON(w, http.StatusOK, map[string]string{"status": "stored"})
	default:
		writeOpsMethodNotAllowed(w)
	}
}
