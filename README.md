# meshery-workflow-poc

Proof of concept for GSoC 2026 — Workflow Engine Integration in Meshery.

Demonstrates:
- Temporal Go worker registered against a local Temporal server
- Design Deploy Workflow: validate → apply → verify with retry policies
- PostgreSQL connected via GORM with AutoMigrate
- HTTP server to trigger workflows

## Run locally
```bash
docker-compose up -d
go run cmd/worker/main.go   # terminal 1
go run cmd/server/main.go   # terminal 2
curl http://localhost:8090/designs/seed
curl http://localhost:8090/designs/deploy
```

Temporal UI: http://localhost:8080
