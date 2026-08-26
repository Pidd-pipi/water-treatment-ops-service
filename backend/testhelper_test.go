package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
)

type testServer struct {
	ts *httptest.Server
}

func newTestServer(app *OpsApp) *testServer {
	mux := newOpsMux(newUnitStore(), app)
	return &testServer{ts: httptest.NewServer(mux)}
}

func (s *testServer) Close() { s.ts.Close() }

func (s *testServer) Get(path string) (int, string) {
	resp, err := http.Get(s.ts.URL + path)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	var buf strings.Builder
	_, _ = ioCopy(&buf, resp.Body)
	return resp.StatusCode, buf.String()
}

func (s *testServer) Post(path, body string) (int, string) {
	resp, err := http.Post(s.ts.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	var buf strings.Builder
	_, _ = ioCopy(&buf, resp.Body)
	return resp.StatusCode, buf.String()
}

func (s *testServer) Put(path, body string) (int, string) {
	request, err := http.NewRequest(http.MethodPut, s.ts.URL+path, strings.NewReader(body))
	if err != nil {
		return 0, err.Error()
	}
	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	var buf strings.Builder
	_, _ = ioCopy(&buf, resp.Body)
	return resp.StatusCode, buf.String()
}

func ioCopy(dst *strings.Builder, src interface{ Read([]byte) (int, error) }) (int64, error) {
	buffer := make([]byte, 4096)
	var total int64
	for {
		n, err := src.Read(buffer)
		if n > 0 {
			dst.Write(buffer[:n])
			total += int64(n)
		}
		if err != nil {
			return total, err
		}
	}
}
