# Backend

This directory is the Go module `water-treatment-ops-service`.
The application entry point is `main.go`; runtime web assets are under `web/`.

```bash
go test ./...
go build ./...
go run .
```

The service listens on port `8080` by default and supports `PORT`.
