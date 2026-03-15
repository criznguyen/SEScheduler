# Epic: Job Scheduler & Event Bus

## Project type
Platform/Infra — Scheduler service + Publish/Subscribe event bus (Kafka/RabbitMQ-style) for background jobs and inter-service communication.

## Problem
- Cần xử lý **cron jobs** và tác vụ nền (scheduled/interval) một cách tin cậy.
- Cần **nền tảng giao tiếp** giữa các service qua cơ chế Publish/Subscribe (event bus).
- Cùng một sản phẩm phải phục vụ **SME** (đơn giản, ít cấu hình) và **Enterprise** (multi-tenant, RBAC, HA, audit, quota).

## Success Metrics
- SME: Cài đặt ≤ 5 phút (DB + API_KEY), chạy job HTTP callback ngay.
- Enterprise: Đáp ứng P0 (distributed lock, idempotency, đa key, RBAC, SSRF, HA, audit, secret management).
- Event Bus: **Implement cả Kafka và RabbitMQ**; chuyển đổi broker qua **env key** (ví dụ `BROKER_TYPE=kafka` hoặc `BROKER_TYPE=rabbitmq`); API thống nhất cho producer/consumer.

## User Stories

### SME (dự án nhỏ)
1. **SME-1** — As a developer, I want to **CRUD job** (cron/interval) với handler HTTP để đăng ký và chạy job theo lịch.
2. **SME-2** — As an operator, I need **một API key** (env) bảo vệ API mà không cần DB lưu key.
3. **SME-3** — As an operator, I run **một Worker** chạy job theo lịch, ghi run (success/failed), lock in-process.
4. **SME-4** — As a developer, I want **retry** cơ bản (số lần + backoff) khi job fail.
5. **SME-5** — As an operator, I need **health check** (API + DB) cho monitor cơ bản.
6. **SME-6** — As a developer, I want **list jobs + list runs** (pagination đơn giản) để debug và theo dõi.
7. **SME-7** — As an operator, I want **cài đặt đơn giản** (Docker Compose hoặc vài lệnh); chỉ cần DB + env (API_KEY, DATABASE_URL).

### Enterprise (tính năng bật thêm)
8. **E-DIST** — As an operator, I need **distributed lock** khi > 1 Worker; **idempotency run** để retry không gây double execution.
9. **E-SEC** — As a security admin, I need **đa API key**, **RBAC**, **audit log**, **SSRF allowlist** cho handler URL, TLS, encryption at rest.
10. **E-MT** — As a tenant admin, I need **tenant isolation**, **quota per tenant**, **usage/billing metrics**.
11. **E-HA** — As an operator, I need **API stateless + replica**, **Worker scale + lock**, **DB HA**, **broker HA**, **health/liveness/readiness**.
12. **E-OBS** — As an SRE, I need **Prometheus metrics**, **distributed tracing**, **structured logging**, **alerting**, **run history query**.
13. **E-DAT** — As an operator, I need **retention policy**, **idempotency storage**, optional **data residency**.
14. **E-SCH** — As a developer, I need **cron + timezone**, **timeout per job**, **retry/backoff** cấu hình, optional **resource limit** và **nhiều handler** (script, container, queue).
15. **E-API** — As an integrator, I need **REST API versioned**, **rate limiting**, optional **webhook/event** khi job complete/fail.
16. **Event Bus** — As a service owner, I need **publish** và **subscribe** events qua Kafka hoặc RabbitMQ để giao tiếp giữa các service. **Yêu cầu**: implement **cả Kafka và RabbitMQ**; chọn broker tại runtime qua **env key** (vd. `BROKER_TYPE=kafka` | `BROKER_TYPE=rabbitmq`); khi không set hoặc giá trị khác thì không dùng broker (noop).

## Acceptance Criteria (High-level)
- [ ] SME: Chỉ cần DATABASE_URL + API_KEY; không bắt buộc Redis/Vault/cluster.
- [ ] Enterprise: Multi-tenant, RBAC, audit, distributed lock, quota bật qua config/plan; khi tắt thì hành vi giống SME.
- [ ] Một codebase; SME-first default; optional features không làm chậm đường đi SME.
- [ ] Event Bus: API Publish/Subscribe; **implement cả Kafka và RabbitMQ**; chuyển đổi qua **env key** `BROKER_TYPE` (kafka | rabbitmq | để trống = noop).
- [ ] P0 Enterprise: E-DIST-1, E-DIST-4, E-SEC-1, E-SEC-2, E-SEC-4, E-HA-1, E-HA-3, E-HA-5, E-SEC-3, E-CMP-2.

## Priority
- **Must have**: SME-1..7, Event Bus core (publish/subscribe) **với cả Kafka và RabbitMQ implement**, **switch bằng env key** (`BROKER_TYPE`), P0 Enterprise (distributed lock, idempotency, đa key, RBAC, SSRF, HA, audit, secret management).
- **Should have**: E-MT, E-OBS, E-DAT retention, E-SCH (cron/timezone, timeout, retry), E-API rate limit.
- **Could have**: E-MT-3 billing, E-DIST-3 queue overlap, E-SCH-3/4 resource/handler, E-DAT-3 residency, E-API-3 webhook.

## Dependencies & Risks
- Event Bus: **Bắt buộc implement cả Kafka và RabbitMQ**; chọn broker qua **env key** `BROKER_TYPE` (kafka | rabbitmq); không set = noop.
- Risk: SME không được “trả giá” bởi code path Enterprise — cần feature flags/config rõ ràng.

## Handoff to Business BA
- Input: Epic này + bảng SME vs Enterprise + bảng yêu cầu chi tiết (E-DIST, E-SEC, E-MT, E-HA, E-OBS, E-DAT, E-SCH, E-CMP, E-API) và SME-1..7.
- Output mong đợi: FRS, process flows, use cases, glossary → docs/sdlc/ba/business/.
