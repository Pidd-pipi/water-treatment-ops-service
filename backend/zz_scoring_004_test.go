package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTelemetrySnapshotConcurrentRace(t *testing.T) {
	agg := newTelemetryAggregator(256)
	agg.Start()
	defer agg.Stop()
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < 300; j++ {
				_ = agg.Ingest(context.Background(), TelemetryReading{
					UnitID: fmt.Sprintf("U-%02d", n%4), Metric: "flow", Value: float64(j),
				})
			}
		}(i)
	}
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 300; j++ {
				_ = agg.Snapshot()
				_, _ = agg.UnitSnapshot("U-00")
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestTelemetryHTTPConcurrentRace(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	cancel := startOpsBackground(app)
	defer stopOpsBackground(app, cancel, 50*time.Millisecond)
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < 60; j++ {
				body := fmt.Sprintf(`{"unit_id":"U-%02d","metric":"turbidity","value":%d.5}`, n%3, j%10)
				resp, err := http.Post(ts.URL+"/api/ops/telemetry", "application/json", strings.NewReader(body))
				if err == nil {
					resp.Body.Close()
				}
			}
		}(i)
	}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 60; j++ {
				resp, err := http.Get(ts.URL + "/api/ops/telemetry")
				if err == nil {
					resp.Body.Close()
				}
				resp2, err2 := http.Get(ts.URL + "/api/ops/telemetry/U-00")
				if err2 == nil {
					resp2.Body.Close()
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestTelemetryIngestWhileSnapshot(t *testing.T) {
	agg := newTelemetryAggregator(512)
	agg.Start()
	defer agg.Stop()
	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < 500; j++ {
			_ = agg.Ingest(context.Background(), TelemetryReading{UnitID: "U-01", Metric: "flow", Value: float64(j)})
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < 500; j++ {
			_ = agg.Snapshot()
		}
	}()
	close(start)
	wg.Wait()
	deadline := time.Now().Add(3 * time.Second)
	for {
		snapshot, ok := agg.UnitSnapshot("U-01")
		if ok {
			if agg := snapshot["flow"]; agg.Count > 0 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("U-01 无聚合结果")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
