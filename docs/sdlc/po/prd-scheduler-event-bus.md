# Product Requirements Document: Scheduler Service & Event Bus

## 1. Tổng quan

| Mục | Nội dung |
|-----|----------|
| **Sản phẩm** | Scheduler Service + Event Bus |
| **Đối tượng** | SME (startup, team nhỏ) và Enterprise (đa tenant, quy mô lớn, tuân thủ) |
| **Mô hình** | Một codebase; SME mặc định đơn giản; Enterprise bật thêm qua config/plan |

## 2. Phạm vi

### 2.1 Scheduler Service
- **Cron / interval jobs**: Đăng ký job với handler (HTTP callback mặc định; mở rộng: script, container, queue).
- **Worker**: Thực thi job theo lịch; SME: 1 Worker in-process lock; Enterprise: N Worker + distributed lock (Postgres/Redis).
- **Run tracking**: Ghi run (success/failed), retry, idempotency (Enterprise).
- **API**: CRUD job, list jobs, list runs, health; versioned REST; optional rate limit, webhook.

### 2.2 Event Bus
- **Publish/Subscribe**: Các service publish event và subscribe topic/channel (Kafka/RabbitMQ).
- **Implement cả Kafka và RabbitMQ**: Hai backend đều phải được implement; chuyển đổi tại runtime qua **env key** `BROKER_TYPE` (`kafka` | `rabbitmq`); không set hoặc giá trị khác = không dùng broker (noop).
- **Tích hợp**: Một API/contract thống nhất; code chọn implementation theo `BROKER_TYPE`.

## 3. Ràng buộc SME vs Enterprise

- **SME-first default**: Cài xong chạy với DB + API_KEY; không bắt buộc Redis, Vault, cluster.
- **Enterprise = optional**: MULTI_TENANT, RBAC_ENABLED, DISTRIBUTED_LOCK, AUDIT_LOG_ENABLED, QUOTA_ENABLED bật qua env/config.
- **Không ép SME**: Khi không bật multi-tenant thì không cần tenant_id; schema và flow đơn giản.

## 4. Yêu cầu theo nhóm (tóm tắt)

| Nhóm | SME | Enterprise |
|------|-----|------------|
| Phân tán | 1 Worker, in-process lock | Distributed lock, idempotency run |
| Bảo mật | 1 API key, HTTPS khuyến nghị | Đa key, RBAC, audit, SSRF allowlist, secret manager |
| Multi-tenant | Không cần | tenant_id, quota, usage |
| HA | 1 API, 1 Worker, 1 DB | N replica, Worker + lock, DB HA, broker cluster |
| Observability | Log stdout, health | Prometheus, tracing, structured log, alerting |
| Dữ liệu | Retention optional | Retention, idempotency store, data residency (tùy chọn) |

## 5. Ưu tiên (Enterprise)

- **P0**: E-DIST-1 (lock), E-DIST-4 (idempotency), E-SEC-1,2,4, E-HA-1,3,5, E-SEC-3 (audit), E-CMP-2 (secret).
- **P1**: E-MT-1,2, E-OBS-1,2,3,4, E-DAT-1,2, E-SCH-1,2,5.
- **P2**: E-MT-3, E-DIST-3, E-SCH-3,4, E-DAT-3, E-API-2,3.

## 6. Event Bus — Yêu cầu chính

- Publish event (topic/channel, payload).
- Subscribe (consumer) đăng ký topic; nhận event (pull hoặc push tùy broker).
- **Implement cả Kafka và RabbitMQ**: Cả hai broker phải có implementation; **switch bằng env key** `BROKER_TYPE`:
  - `BROKER_TYPE=kafka` → dùng Kafka (vd. env `BROKER_KAFKA_ADDR`).
  - `BROKER_TYPE=rabbitmq` → dùng RabbitMQ (vd. env `BROKER_RABBIT_URL`).
  - Không set hoặc giá trị khác → NoopBus (không kết nối broker).
- SME: Có thể chạy với 1 broker instance; Enterprise: broker cluster, HA.

## 7. Out of scope (phiên bản này)

- UI quản lý job (có thể phase sau).
- Built-in handler “script/container” chi tiết (có thể phase sau); ưu tiên HTTP callback.

## 8. Chấp nhận hoàn thành Epic

- SME: Docker Compose chạy với DB + API_KEY; tạo job HTTP, list jobs/runs, health OK.
- Enterprise: Bật MULTI_TENANT, RBAC, DISTRIBUTED_LOCK; tạo job với tenant_id; audit log có record; không double run khi retry (idempotency).
- Event Bus: **Cả Kafka và RabbitMQ đã implement**; chuyển đổi qua env key `BROKER_TYPE`; publish event và subscribe nhận được event đúng với broker đã chọn.
