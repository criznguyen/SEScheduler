# Team Breakdown: Scheduler Service & Event Bus

**Project type**: API / backend + platform (no UI in scope).

| Team | Scope | Dependencies |
|------|--------|---------------|
| **Backend** | Scheduler API (CRUD job, list runs, health), Worker (poll, lock, execute HTTP handler, retry), Event Bus adapter (Publish/Subscribe abstraction), DB access, auth (API key, optional RBAC) | Technical spec (API, DB schema), ADRs |
| **Platform** | Docker Compose, K8s manifests, DB migrations, optional Prometheus/health, broker config (Kafka/RabbitMQ) | Technical spec, ADRs |

## Acceptance criteria per area

- **Backend — Scheduler**: SME mode với API_KEY env; CRUD job; 1 Worker in-process lock; list jobs/runs; health. Enterprise: distributed lock (Postgres/Redis), idempotency, multi-tenant, RBAC, audit, SSRF allowlist.
- **Backend — Event Bus**: Interface Publish(topic, payload); implementation Kafka và RabbitMQ; config BROKER_TYPE.
- **Platform**: Docker Compose chạy API + Worker + Postgres (+ optional broker); K8s templates; migrations chạy được.

## Handoff to QE + Dev

- **QE (docs)**: Test plan, test cases từ FRS + API spec + process flows.
- **Dev**: Implement theo API spec + DB schema; Tech Lead + Senior Backend (implementation).
