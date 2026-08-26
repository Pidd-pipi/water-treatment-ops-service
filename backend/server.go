package main

import (
	"context"
	"net/http"
	"time"
)

func newServer(store *UnitStore) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.Handle("/api/tanks", unitHandler{store: store})
	mux.Handle("/api/tanks/", unitHandler{store: store})
	mux.HandleFunc("/", staticHandler)
	return mux
}

// newOpsMux 构造带运维域 API 的路由。
func newOpsMux(store *UnitStore, app *OpsApp) *http.ServeMux {
	mux := newServer(store)
	app.registerOpsRoutes(mux)
	return mux
}

// startOpsBackground 启动运维域的常驻后台任务。
func startOpsBackground(app *OpsApp) context.CancelFunc {
	app.telemetry.Start()
	app.sweeper.Start()
	app.duty.Start()
	app.cache.Start()
	ctx, cancel := context.WithCancel(context.Background())
	go app.dosing.Run(ctx)
	return cancel
}

// stopOpsBackground 停止运维域后台任务并等待退出。
func stopOpsBackground(app *OpsApp, cancel context.CancelFunc, timeout time.Duration) {
	cancel()
	app.telemetry.Stop()
	app.sweeper.Stop()
	app.duty.Stop()
	app.cache.Stop()
	time.Sleep(timeout)
}
