# API Spec: Scheduler Service & Event Bus

**Base path**: `/api/v1`  
**Versioning**: URL prefix `/api/v1`  
**Auth**: Header `X-API-Key: <key>` hoặc `Authorization: Bearer <key>`  
**Error format**: `{ "code": "string", "message": "string", "request_id": "string" }`  
**Pagination**: `limit` (default 20, max 100), `offset` hoặc `cursor`

---

## Scheduler API

### Jobs

| Method | Path | Purpose |
|--------|------|---------|
| POST | /api/v1/jobs | Create job |
| GET | /api/v1/jobs | List jobs (filter: status, tenant_id when MT) |
| GET | /api/v1/jobs/:id | Get job by id |
| PUT | /api/v1/jobs/:id | Update job |
| DELETE | /api/v1/jobs/:id | Delete job |
| POST | /api/v1/jobs/:id/trigger | Trigger run now (optional idempotency_key) |

**Create/Update Job — Request body**
```json
{
  "name": "string",
  "schedule": "0 * * * *",
  "schedule_type": "cron | interval",
  "interval_seconds": 0,
  "timezone": "UTC",
  "handler": {
    "type": "http",
    "url": "https://example.com/callback",
    "method": "POST",
    "headers": {}
  },
  "timeout_seconds": 300,
  "retry_policy": {
    "max_retries": 3,
    "backoff_type": "fixed | exponential",
    "backoff_seconds": 60
  },
  "overlap_policy": "skip | queue | parallel",
  "tenant_id": "optional when MULTI_TENANT=true"
}
```

**Response**: 201 + `{ "id": "uuid", "name": "...", "next_run_at": "ISO8601", ... }`

### Runs

| Method | Path | Purpose |
|--------|------|---------|
| GET | /api/v1/runs | List runs (filter: job_id, status, tenant_id, from, to) |
| GET | /api/v1/runs/:id | Get run by id |

**Run resource**
```json
{
  "id": "uuid",
  "job_id": "uuid",
  "status": "pending | running | success | failed",
  "scheduled_at": "ISO8601",
  "started_at": "ISO8601",
  "finished_at": "ISO8601",
  "attempt": 1,
  "error_message": "string",
  "trace_id": "string"
}
```

### Health

| Method | Path | Purpose |
|--------|------|---------|
| GET | /health | Liveness (200) |
| GET | /ready | Readiness — DB (and broker if used) (200/503) |

---

## Event Bus API

**Backend chọn theo env**: `BROKER_TYPE=kafka` (Kafka), `BROKER_TYPE=rabbitmq` (RabbitMQ), không set = noop. Env: `BROKER_KAFKA_ADDR` (vd. localhost:9092), `BROKER_RABBIT_URL` (vd. amqp://guest:guest@localhost:5672/).

### Publish

| Method | Path | Purpose |
|--------|------|---------|
| POST | /api/v1/events/publish | Publish event to topic |

**Request**
```json
{
  "topic": "string",
  "payload": {},
  "headers": {},
  "key": "optional partition/key"
}
```

**Response**: 202 Accepted + `{ "message_id": "string" }` (or offset tùy broker)

### Subscribe (consumer registration — optional pattern)

Nếu API cho phép đăng ký consumer/webhook:
| Method | Path | Purpose |
|--------|------|---------|
| POST | /api/v1/events/subscriptions | Register subscription (topic, callback URL) |

*(Consume thực tế thường qua SDK hoặc broker client; API có thể chỉ cần Publish. Subscribe có thể là worker pull từ broker.)*

---

## Common

- **Rate limiting (Enterprise)**: 429 Too Many Requests; header `Retry-After`.
- **Tenant**: Khi MULTI_TENANT=true, `X-Tenant-Id` header hoặc tenant_id trong body; API filter theo tenant.
- **Idempotency**: POST trigger có thể gửi `Idempotency-Key: <key>`; trả 200 + run đã có nếu key trùng.
