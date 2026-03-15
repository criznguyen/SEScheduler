# SEScheduler — Job Scheduler & Event Bus

Scheduler service cho **cron/interval jobs** và nền tảng **Event Bus** (Publish/Subscribe). Một codebase phục vụ **SME** (đơn giản) và **Enterprise** (multi-tenant, RBAC, distributed lock, audit).

## SME — Chạy nhanh

**Yêu cầu:** PostgreSQL, biến môi trường `API_KEY`, `DATABASE_URL`.

```bash
export DATABASE_URL="postgres://user:pass@localhost:5432/scheduler?sslmode=disable"
export API_KEY=my-secret
go run ./cmd/api
# Terminal khác:
go run ./cmd/worker
```

**Docker Compose (SME):**
```bash
export API_KEY=my-secret
docker compose up -d
# API: http://localhost:8080
# Health: GET /health, GET /ready
```

Migration chạy tự động khi API khởi động.

## API (v1)

- `POST /api/v1/jobs` — Tạo job (cron hoặc interval, handler HTTP)
- `GET /api/v1/jobs`, `GET /api/v1/jobs/:id` — List / get job
- `PUT /api/v1/jobs/:id`, `DELETE /api/v1/jobs/:id` — Cập nhật / xóa
- `GET /api/v1/runs`, `GET /api/v1/runs/:id` — List / get run
- `GET /health`, `GET /ready` — Liveness / readiness

Header: `X-API-Key: <key>` hoặc `Authorization: Bearer <key>`.

## Enterprise (bật qua config)

| Env | Mô tả |
|-----|--------|
| `MULTI_TENANT=true` | Mỗi job có tenant_id; API filter theo tenant |
| `RBAC_ENABLED=true` | Phân quyền theo role (admin, operator, viewer, tenant_admin) |
| `DISTRIBUTED_LOCK=postgres` | Lock phân tán khi > 1 Worker (advisory lock) |
| `AUDIT_LOG_ENABLED=true` | Ghi audit log |
| `QUOTA_ENABLED=true` | Giới hạn theo tenant |
| `BROKER_TYPE=kafka` hoặc `rabbitmq` | Event Bus backend |

## Event Bus

Interface Publish/Subscribe trong `internal/events`. Hiện có NoopBus (mặc định). Kafka và RabbitMQ implementation có thể bật khi `BROKER_TYPE` được cấu hình.

## Cấu trúc

- `cmd/api` — HTTP API
- `cmd/worker` — Worker poll job, lock, gọi HTTP handler, ghi run
- `internal/config` — Cấu hình từ env
- `internal/store` — PostgreSQL (jobs, runs)
- `internal/scheduler` — Cron/interval next run
- `internal/events` — Event Bus abstraction
- `internal/migrate` — DB migrations (embed)
- `docs/sdlc/` — PO, BA, Architecture, Technical, QE, Deploy

## Tài liệu SDLC

- **PO**: `docs/sdlc/po/epic-job-scheduler-event-bus.md`, `prd-scheduler-event-bus.md`
- **Business BA**: `docs/sdlc/ba/business/frs-scheduler-event-bus.md`, `process-flows-scheduler-event-bus.md`
- **Architecture**: `docs/sdlc/architecture/` (system context, container diagram, ADR-001..005)
- **Technical BA**: `docs/sdlc/ba/technical/api-spec-scheduler-event-bus.md`, `db-schema-scheduler-event-bus.md`
- **QE**: `docs/sdlc/qe/test-plan-scheduler-event-bus.md`, `test-cases-scheduler-event-bus.md`
- **Deploy**: `docs/sdlc/deploy/scheduler-docker-compose.md`, `deploy/k8s/`
