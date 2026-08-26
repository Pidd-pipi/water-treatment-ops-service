package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type modeRequest struct {
	Mode string `json:"mode"`
}

type unitHandler struct{ store *UnitStore }

func (h unitHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/tanks" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tanks": h.store.List()})
		return
	}
	if r.Method != http.MethodPost || !strings.HasPrefix(r.URL.Path, "/api/tanks/") {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/tanks/"), "/")
	if len(parts) != 2 || parts[1] != "mode" || parts[0] == "" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	var request modeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateMode(request.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	unit, exists, changed := h.store.ChangeMode(parts[0], request.Mode)
	if !exists {
		writeError(w, http.StatusNotFound, "tank not found")
		return
	}
	if !changed {
		writeError(w, http.StatusConflict, "invalid mode transition")
		return
	}
	writeJSON(w, http.StatusOK, unit)
}
