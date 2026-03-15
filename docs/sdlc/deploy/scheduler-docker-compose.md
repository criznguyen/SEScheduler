# Scheduler — Docker Compose (SME)

## Quick start

```bash
# Optional: set API key
export API_KEY=my-secret

# Start API + Worker + Postgres (migrations run automatically on API startup)
docker compose up -d
```

## Services

| Service | Port | Description |
|---------|------|-------------|
| api | 8080 | REST API (jobs, runs, health) |
| worker | — | Polls due jobs, runs HTTP callbacks |
| db | 5432 (internal) | PostgreSQL |

## Health

- `GET http://localhost:8080/health` — liveness
- `GET http://localhost:8080/ready` — readiness (DB)

## Event Bus (Kafka / RabbitMQ)

- **Switch bằng env key** `BROKER_TYPE`: `kafka` | `rabbitmq` | không set = noop.
- **Kafka**: `BROKER_TYPE=kafka BROKER_KAFKA_ADDR=kafka:9092 docker compose --profile kafka up -d` (service `kafka` chạy khi dùng profile `kafka`).
- **RabbitMQ**: `BROKER_TYPE=rabbitmq BROKER_RABBIT_URL=amqp://guest:guest@rabbitmq:5672/ docker compose --profile rabbitmq up -d` (service `rabbitmq` chạy khi dùng profile `rabbitmq`).
- Publish: `POST /api/v1/events/publish` body `{"topic":"...", "payload": {...}}` (header `X-API-Key`).

## Enterprise

Set env for API/worker: `MULTI_TENANT=true`, `RBAC_ENABLED=true`, `DISTRIBUTED_LOCK=postgres`, etc. See config package and PRD.
