# Water Treatment Ops Service

基于 Go 实现的水处理运行管理 Web 项目，一款后端服务，面向水厂值班员提供处理单元运行模式管理、
运维工单流转、在线仪表遥测聚合、加药计划调度与超标告警管理。

## Layout

```text
.
├── backend/                 # Go module, application, tests, static assets
├── database/                # persistence extension point
├── output/                  # verification record
├── prompt.txt               # task prompt
├── runtime_smoke.json       # startup contract
├── .env.example
└── .gitignore
```

## API

- `GET /healthz` - health check
- `GET /api/tanks` - list treatment units
- `POST /api/tanks/{id}/mode` - change a unit mode (`standby|filtering|backwash`)
- `GET /api/ops/records` - list/search ops records (query: subject/status/priority/owner/page/page_size)
- `POST /api/ops/records` - create ops record
- `GET /api/ops/records/{id}` - get record
- `POST /api/ops/records/{id}/transition` - transition record status
- `GET /api/ops/records/{id}/audit` - audit events
- `GET /api/ops/snapshot` - domain snapshot
- `POST /api/ops/telemetry` - ingest a telemetry reading
- `GET /api/ops/telemetry` - full aggregation snapshot
- `GET /api/ops/telemetry/{unit}` - single unit snapshot
- `POST /api/ops/dosing/plans` / `GET /api/ops/dosing/plans` - manage dosing plans
- `POST /api/ops/dosing/plans/{id}/apply` - apply dosing now
- `GET /api/ops/dosing/logs` - dosing execution logs
- `PUT /api/ops/cache/{key}` / `GET /api/ops/cache/{key}` - sample result cache
- `GET /api/ops/cache/stats` / `POST /api/ops/cache/evict` - cache stats/eviction
- `POST /api/ops/alerts/rules` / `GET /api/ops/alerts/rules` - alert rules
- `POST /api/ops/alerts/evaluate` - evaluate rules against metric snapshot
- `GET /api/ops/alerts` / `GET /api/ops/alerts/active-count` - alerts
- `POST /api/ops/alerts/{id}/ack` - acknowledge alert
- `GET /api/ops/export/audit.csv` - export audit events CSV
- `GET /api/ops/report` - daily ops report
- `GET /api/ops/sweeper/stats` / `POST /api/ops/sweeper/run` - sweeper stats/manual run
- `GET /` and `GET /app.js` - static operator page

## Run

```bash
cd backend
go test ./...
go build ./...
go run .
```

Default port `8080`, override with `PORT` env.
