# Test Plan: Scheduler Service & Event Bus

## Scope
- **Scheduler**: Job CRUD, list jobs/runs, Worker execution, retry, health; SME mode và Enterprise mode (distributed lock, idempotency, multi-tenant, RBAC, audit, SSRF).
- **Event Bus**: Publish event; Subscribe/consume (qua broker); **cả Kafka và RabbitMQ implement**, **switch bằng env key** `BROKER_TYPE`; test với BROKER_TYPE=kafka và BROKER_TYPE=rabbitmq.
- **API**: REST contracts, error format, pagination, auth (API key, RBAC when enabled).

## Test levels
| Level | Focus |
|-------|--------|
| **Unit** | Job schedule parsing, lock logic, idempotency check, URL allowlist, retry backoff |
| **Integration** | API + DB (CRUD, list); Worker + DB + lock; HTTP handler call; Event Bus publish/consume với broker |
| **Contract** | REST request/response shape; error codes |
| **E2E** | Create job → Worker runs → run recorded; Publish event → Consumer receives |

## Environments
- **SME**: Single process (API+Worker), Postgres, API_KEY env; no Redis, no multi-tenant.
- **Enterprise**: Multi process (API replica, N Worker), Postgres, optional Redis lock, MULTI_TENANT, RBAC, audit; broker (Kafka or RabbitMQ).

## Data
- Test jobs: cron và interval; handler URL allowlisted (test server).
- Idempotency: same key twice → single execution.
- Multi-tenant: tenant A không thấy job tenant B.

## Risks & mitigation
- Flaky: clock/schedule — dùng fixed clock hoặc short interval trong test.
- Broker: testcontainers cho Kafka/RabbitMQ hoặc mock adapter.

## Sign-off
- SME: CRUD, list, 1 Worker run, health, retry cơ bản.
- Enterprise: Distributed lock (no double run), idempotency, tenant isolation, audit log có record, SSRF reject URL ngoài allowlist.
- Event Bus: Publish returns 202; consumer nhận message khi subscribe; **BROKER_TYPE=kafka** và **BROKER_TYPE=rabbitmq** đều hoạt động; BROKER_TYPE trống = NoopBus (202, không gửi broker).
