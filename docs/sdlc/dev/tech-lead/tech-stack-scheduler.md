# Tech Stack: Scheduler Service & Event Bus

## Language & runtime
- **Go 1.21+** — single binary, good for API + Worker (can run same binary with mode flag or separate binaries), strong stdlib and cron/scheduling libs.

## Core dependencies
- **HTTP**: stdlib `net/http` or **chi** (lightweight router).
- **DB**: **pgx** (PostgreSQL driver); **migrate** (golang-migrate) for migrations.
- **Config**: **env** (envconfig) — DATABASE_URL, API_KEY, MULTI_TENANT, RBAC_ENABLED, DISTRIBUTED_LOCK, etc.
- **Cron parsing**: **robfig/cron/v3** (cron expression + timezone).
- **Event Bus**: **confluent-kafka-go** (Kafka); **amqp091-go** (RabbitMQ); internal interface `EventBus` (Publish, Subscribe).

## Structure
```
cmd/
  api/     — HTTP server (jobs, runs, health)
  worker/  — scheduler worker (poll, lock, execute)
internal/
  config/
  api/     — handlers, middleware (auth)
  store/   — postgres (jobs, runs, optional api_keys, audit, idempotency)
  worker/  — runner, lock (in-process + postgres advisory)
  events/  — event bus interface + kafka + rabbitmq
  auth/    — API key validation (env + DB when enterprise)
migrations/
  *.sql
```

## SME vs Enterprise
- **SME**: Single binary or two (api, worker); env API_KEY; in-process lock; no tenant_id in schema required.
- **Enterprise**: Same code; env MULTI_TENANT=true, RBAC_ENABLED=true, DISTRIBUTED_LOCK=postgres; migrations add api_keys, audit_log, idempotency_store; tenant_id in jobs/runs.

## Testing
- **Unit**: stdlib testing; mocks for store and event bus.
- **Integration**: testcontainers (Postgres); optional Kafka/RabbitMQ containers for event bus tests.
- **Target**: Unit coverage ≥ 90% for core logic (store, worker, auth).

## Handoff to Senior Backend
- Implement per API spec and DB schema in docs/sdlc/ba/technical/.
- Start with SME path: API (CRUD job, list runs, health), Worker (poll, in-process lock, HTTP callback, retry), then add Enterprise flags and Event Bus.
