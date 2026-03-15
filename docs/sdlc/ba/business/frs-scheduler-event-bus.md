# Functional Requirements: Scheduler Service & Event Bus

## Glossary
- **Job**: Định nghĩa công việc theo lịch (cron/interval) và handler (HTTP, sau này: script/container/queue).
- **Run**: Một lần thực thi job; có trạng thái (pending, running, success, failed).
- **Worker**: Process thực thi job theo lịch; có thể 1 hoặc N instance (Enterprise).
- **Tenant**: Đơn vị cách ly dữ liệu (Enterprise); SME = single implicit tenant.
- **Event Bus**: Hạ tầng Publish/Subscribe (Kafka/RabbitMQ) cho giao tiếp giữa các service.
- **Idempotency key**: Key duy nhất cho mỗi run để tránh double execution khi retry (Enterprise).

---

## Nhóm 1: Core Scheduling (SME + Enterprise)

### FR-SCH-001: CRUD Job
**Type**: Feature  
**Description**: Hệ thống cho phép tạo, đọc, cập nhật, xóa job. Job gồm: schedule (cron hoặc interval), handler (URL HTTP mặc định), timeout, retry policy, overlap policy (skip/queue/parallel).  
**Trigger**: API call (authenticated).  
**Process Flow**: 1) Client gửi request với API key. 2) Validate key (SME: env; Enterprise: DB/vault). 3) Validate payload (schedule, URL allowlist nếu bật). 4) Nếu multi-tenant bật: gắn tenant_id. 5) Lưu job vào DB. 6) Trả response.  
**Output**: Job created/updated/deleted; 201/200/204.  
**Constraints**: SME: 1 key; Enterprise: RBAC (admin/operator/viewer/tenant-admin).

### FR-SCH-002: List Jobs & List Runs
**Type**: Feature  
**Description**: List jobs và list runs với pagination. Filter theo status, tenant (nếu bật), khoảng thời gian (runs).  
**Trigger**: API call.  
**Process Flow**: 1) Authenticate. 2) Filter theo tenant nếu multi-tenant và role. 3) Query DB với limit/offset. 4) Trả danh sách.  
**Output**: JSON array + pagination metadata.  
**Constraints**: Enterprise: tenant isolation; viewer chỉ đọc.

### FR-SCH-003: Worker Execute Job
**Type**: Feature  
**Description**: Worker định kỳ quét job đến hạn, acquire lock (in-process SME; distributed Enterprise), gọi handler (HTTP), ghi run (success/failed), release lock.  
**Trigger**: Schedule (cron/interval).  
**Process Flow**: 1) Worker query jobs due. 2) Acquire lock per job (E-DIST-1 khi bật). 3) Check idempotency (E-DIST-4 khi bật). 4) Gọi handler (HTTP); validate URL allowlist (E-SEC-4 khi bật). 5) Ghi run; retry nếu fail theo policy. 6) Release lock.  
**Output**: Run record (status, started_at, finished_at, error_message).  
**Constraints**: Overlap policy: skip | queue | parallel. Timeout per job (E-SCH-2).

### FR-SCH-004: Retry & Backoff
**Type**: Feature  
**Description**: Khi run fail, retry theo số lần và backoff (fixed/exponential) cấu hình được; ghi attempt và error_message.  
**Trigger**: Run failed.  
**Process Flow**: 1) Đánh dấu run failed. 2) Nếu retry_count < max_retries: schedule retry sau backoff. 3) Ghi attempt.  
**Output**: Run retried hoặc final failed.  
**Constraints**: SME: cơ bản; Enterprise: idempotency để retry không double-execute.

---

## Nhóm 2: Security & Access (Enterprise optional)

### FR-SEC-001: Đa API key
**Type**: API/Contract  
**Description**: Nhiều API key lưu DB/vault; có thể thu hồi từng key.  
**Trigger**: Config bật (RBAC/đa key).  
**Process Flow**: 1) Key được lưu (hashed); metadata (name, scope, tenant). 2) Request mang key → lookup, validate, revoke check.  
**Output**: Auth success/fail; 401 nếu revoked/invalid.  
**Constraints**: E-SEC-1.

### FR-SEC-002: RBAC
**Type**: Compliance  
**Description**: Role: admin (CRUD job, xem mọi run), operator (run/pause job, xem run), viewer (chỉ đọc), tenant-admin (chỉ job thuộc tenant).  
**Trigger**: Mỗi API call.  
**Process Flow**: 1) Resolve key → user/role + tenant. 2) Check permission cho action + resource. 3) Filter tenant nếu cần.  
**Output**: 200 hoặc 403.  
**Constraints**: E-SEC-2.

### FR-SEC-003: Audit Log
**Type**: Compliance  
**Description**: Ghi log ai (user/key/tenant), làm gì (tạo/sửa/xóa job, trigger run), khi nào, từ đâu (IP, request_id); lưu query/export được.  
**Trigger**: Mutating action khi AUDIT_LOG_ENABLED=true.  
**Process Flow**: 1) Sau action: ghi audit record. 2) Lưu vào store (DB hoặc dedicated).  
**Output**: Audit trail cho SIEM/compliance.  
**Constraints**: E-SEC-3, E-CMP-1.

### FR-SEC-004: SSRF Allowlist (Handler URL)
**Type**: Security  
**Description**: Chỉ cho phép host/pattern được cấu hình cho handler URL; không gọi metadata, internal IP, localhost trừ khi explicitly allowed.  
**Trigger**: Tạo/cập nhật job hoặc khi Worker gọi handler.  
**Process Flow**: 1) Validate URL against allowlist (env/config). 2) Reject nếu không nằm trong allowlist.  
**Output**: Job rejected 400 hoặc run failed với reason.  
**Constraints**: E-SEC-4.

---

## Nhóm 3: Multi-tenant (Enterprise optional)

### FR-MT-001: Tenant Isolation
**Type**: Feature  
**Description**: Mỗi job gắn tenant_id; mọi API filter theo tenant; tenant A không thấy/sửa job tenant B.  
**Trigger**: MULTI_TENANT=true.  
**Process Flow**: 1) API resolve tenant từ key/header. 2) CRUD/list filter theo tenant_id.  
**Output**: Chỉ resource thuộc tenant.  
**Constraints**: E-MT-1.

### FR-MT-002: Quota per Tenant
**Type**: Feature  
**Description**: Giới hạn: số job tối đa, số run/giờ hoặc/ngày, số job chạy đồng thời; trả 429 khi vượt.  
**Trigger**: Tạo job hoặc trigger run khi QUOTA_ENABLED=true.  
**Process Flow**: 1) Kiểm tra quota tenant. 2) Nếu vượt → 429.  
**Output**: 201 hoặc 429.  
**Constraints**: E-MT-2.

---

## Nhóm 4: Distributed Execution (Enterprise optional)

### FR-DIST-001: Distributed Lock
**Type**: Non-functional  
**Description**: Khi nhiều Worker, mỗi job chỉ thực thi bởi một Worker tại một thời điểm (Postgres advisory lock hoặc Redis lock).  
**Trigger**: DISTRIBUTED_LOCK=postgres|redis; > 1 Worker.  
**Process Flow**: 1) Worker cố acquire lock (job_id hoặc shard). 2) Nếu được lock → execute; không thì skip (hoặc queue tùy overlap). 3) Release lock sau khi xong.  
**Output**: Không double execution.  
**Constraints**: E-DIST-1.

### FR-DIST-002: Idempotency Run
**Type**: Feature  
**Description**: Mỗi run có idempotency key (job_id + scheduled time hoặc client cung cấp); retry không gây double execution nếu run đã thành công.  
**Trigger**: Mỗi run (Enterprise).  
**Process Flow**: 1) Trước execute: check idempotency store. 2) Nếu đã có run success với key → skip execute, trả kết quả đã lưu. 3) Nếu chưa: execute, ghi key + result.  
**Output**: Một execution logic cho mỗi idempotency key.  
**Constraints**: E-DIST-4, E-DAT-2.

---

## Nhóm 5: Event Bus

### FR-EVB-001: Publish Event
**Type**: API/Contract  
**Description**: Service gửi event lên topic/channel (Kafka topic hoặc RabbitMQ exchange/routing). Payload + optional headers.  
**Trigger**: API call hoặc nội bộ (ví dụ job complete).  
**Process Flow**: 1) Client gọi API Publish (topic, payload). 2) Backend map sang broker (Kafka publish hoặc RabbitMQ publish). 3) Broker xác nhận.  
**Output**: 202 Accepted hoặc 200; message_id/offset tùy broker.  
**Constraints**: TLS khi bật; rate limit theo key/tenant (Enterprise).

### FR-EVB-002: Subscribe / Consume Event
**Type**: API/Contract  
**Description**: Consumer đăng ký topic; nhận event (pull hoặc push). API thống nhất cho Kafka consumer group hoặc RabbitMQ queue.  
**Trigger**: Consumer poll hoặc broker push.  
**Process Flow**: 1) Consumer subscribe topic. 2) Nhận message từ broker. 3) Trả payload (+ trace_id nếu bật).  
**Output**: Event payload; ack/nack cho broker.  
**Constraints**: Enterprise: tracing, structured log.

### FR-EVB-003: Event Bus — Implement cả Kafka và RabbitMQ, switch bằng env key
**Type**: Non-functional  
**Description**: **Bắt buộc implement cả Kafka và RabbitMQ.** Một abstraction (interface) cho Publish/Subscribe; hai implementation tương ứng. Chọn broker tại runtime qua **env key** `BROKER_TYPE`.  
**Trigger**: Startup/config.  
**Process Flow**: 1) Đọc `BROKER_TYPE` (kafka | rabbitmq | trống/khác). 2) Nếu `kafka` → khởi tạo Kafka client (dùng `BROKER_KAFKA_ADDR`). 3) Nếu `rabbitmq` → khởi tạo RabbitMQ client (dùng `BROKER_RABBIT_URL`). 4) Nếu trống hoặc giá trị khác → NoopBus (không kết nối broker). 5) API/worker dùng interface chung.  
**Output**: Có thể đổi broker chỉ bằng thay env, không đổi code/API contract.  
**Constraints**: HA khi broker cluster (E-HA-4). PO: cả hai broker phải có implementation sẵn.

---

## Nhóm 6: HA & Observability

### FR-HA-001: Health Check
**Type**: Non-functional  
**Description**: Endpoint health (và liveness/readiness tách biệt) phản ánh dependency (DB, broker); 503 khi dependency down.  
**Trigger**: Kube/orchestrator probe hoặc manual.  
**Process Flow**: 1) Check DB connectivity. 2) Nếu dùng broker: check broker. 3) Trả 200 hoặc 503.  
**Output**: E-HA-5.

### FR-OBS-001: Metrics (Prometheus)
**Type**: Non-functional  
**Description**: Export metrics: số job run success/failed, latency run, queue depth, job theo trạng thái.  
**Trigger**: Scrape /metrics.  
**Constraints**: E-OBS-1.

### FR-OBS-002: Run History Query
**Type**: Data/Report  
**Description**: Query run theo job, tenant, khoảng thời gian, status; pagination; export CSV/API.  
**Trigger**: API call.  
**Constraints**: E-OBS-5.

---

## Bảng áp dụng SME vs Enterprise

| FR | SME | Enterprise |
|----|-----|------------|
| FR-SCH-001..004 | ✓ | ✓ |
| FR-SEC-001..004 | 1 key (env) | Đa key, RBAC, audit, SSRF |
| FR-MT-001,002 | — | ✓ khi bật |
| FR-DIST-001,002 | In-process; no idempotency | ✓ |
| FR-EVB-001..003 | ✓ (1 broker) | ✓ (cluster) |
| FR-HA-001, FR-OBS-* | Health cơ bản | Full health + metrics + history |
