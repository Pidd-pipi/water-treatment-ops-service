package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnitHTTPFlow(t *testing.T) {
	ts := httptest.NewServer(newServer(newUnitStore()))
	defer ts.Close()
	for _, path := range []string{"/healthz", "/api/tanks", "/", "/app.js"} {
		response, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: got %d", path, response.StatusCode)
		}
	}
	post := func(id, body string) int {
		response, err := http.Post(ts.URL+"/api/tanks/"+id+"/mode", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		return response.StatusCode
	}
	if got := post("U-02", `{"mode":"filtering"}`); got != http.StatusOK {
		t.Fatalf("valid mode: got %d", got)
	}
	if got := post("U-02", `{"mode":"unknown"}`); got != http.StatusBadRequest {
		t.Fatalf("bad mode: got %d", got)
	}
	if got := post("U-02", `{"mode":"standby"}`); got != http.StatusOK {
		t.Fatalf("return standby: got %d", got)
	}
	if got := post("missing", `{"mode":"filtering"}`); got != http.StatusNotFound {
		t.Fatalf("missing tank: got %d", got)
	}
}
