# Container Diagram: Scheduler Service & Event Bus

## C4 Level 2 — Containers

```mermaid
flowchart TB
    subgraph "Scheduler & Event Bus System"
        API[Scheduler API\nREST, stateless]
        Worker[Worker\nPoll due jobs, execute]
        EB[Event Bus Adapter\nPublish/Subscribe abstraction]
    end

    subgraph "External"
        DB[(PostgreSQL\njobs, runs, keys, audit)]
        Broker[Message Broker\nKafka or RabbitMQ]
        Handlers[HTTP Handlers\nJob callbacks]
    end

    Client[API Clients] -->|HTTPS + API Key| API
    API --> DB
    API --> EB
    EB --> Broker
    Worker --> DB
    Worker -->|Lock (in-process or distributed)| DB
    Worker -->|HTTP callback| Handlers
    Worker -->|Optional: publish on complete| EB
```

## Components

| Container | Responsibility |
|-----------|----------------|
| **Scheduler API** | REST CRUD job, list jobs/runs, health; auth (API key; RBAC khi bật); optional audit, rate limit. Stateless → N replica. |
| **Worker** | Poll DB cho jobs due; acquire lock (in-process hoặc Postgres/Redis); gọi handler; ghi run; retry; idempotency (Enterprise). Có thể 1 hoặc N instance. |
| **Event Bus Adapter** | Abstraction Publish/Subscribe; implementation Kafka và RabbitMQ; API thống nhất cho producer/consumer. |
| **PostgreSQL** | Job store, runs, (optional) api_keys, audit_log, idempotency; advisory lock khi DISTRIBUTED_LOCK=postgres. |
| **Message Broker** | Kafka hoặc RabbitMQ — event storage và delivery. |
| **HTTP Handlers** | External URLs được gọi bởi Worker; allowlist khi SSRF bật. |

## Data flow (summary)
- **Job lifecycle**: API → DB (job); Worker reads DB → lock → HTTP handler → DB (run).
- **Event Bus**: API/Worker → Event Bus Adapter → Broker; Consumer ← Broker ← Event Bus Adapter.
