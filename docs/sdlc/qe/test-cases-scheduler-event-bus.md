# Test Cases: Scheduler Service & Event Bus

---

## TC-SCH-001: Create job (SME)
**Type**: API  
**Precondition**: API_KEY env set; DB empty.  
**Steps**: POST /api/v1/jobs with valid body (cron, handler URL in allowlist).  
**Expected**: 201, body contains id, name, next_run_at; GET /api/v1/jobs/:id returns same job.  
**Links**: FR-SCH-001, SME-1.

---

## TC-SCH-002: Create job — invalid schedule
**Type**: API  
**Precondition**: API_KEY set.  
**Steps**: POST /api/v1/jobs with invalid cron.  
**Expected**: 400, error code/message.

---

## TC-SCH-003: Create job — SSRF (Enterprise)
**Type**: API  
**Precondition**: SSRF allowlist enabled; allowlist does not include metadata/internal IP.  
**Steps**: POST /api/v1/jobs with handler URL = http://169.254.169.254/.  
**Expected**: 400 rejected.

---

## TC-SCH-004: List jobs with pagination
**Type**: API  
**Precondition**: Several jobs exist.  
**Steps**: GET /api/v1/jobs?limit=2&offset=0.  
**Expected**: 200, array length ≤ 2, pagination meta.

---

## TC-SCH-005: Worker executes job
**Type**: Integration  
**Precondition**: Job due; Worker running; mock HTTP handler.  
**Steps**: Wait for next_run_at or trigger; Worker acquires lock, calls handler.  
**Expected**: Run record created (status success or failed); handler received request; run has started_at, finished_at.

---

## TC-SCH-006: Retry on failure
**Type**: Integration  
**Precondition**: Job with retry_policy; handler returns 5xx first time.  
**Steps**: Worker runs; first run fails; retry scheduled.  
**Expected**: Run attempt 2 (or more) until success or max_retries; error_message stored.

---

## TC-DIST-001: Distributed lock — no double execution (Enterprise)
**Type**: Integration  
**Precondition**: 2 Workers; 1 job due; DISTRIBUTED_LOCK=postgres.  
**Steps**: Both Workers poll; one acquires lock.  
**Expected**: Exactly one run record for that schedule; other Worker skips or queues per overlap_policy.

---

## TC-DIST-002: Idempotency (Enterprise)
**Type**: API + Integration  
**Precondition**: Idempotency enabled; job exists.  
**Steps**: POST /api/v1/jobs/:id/trigger with same Idempotency-Key twice.  
**Expected**: First 200/201 with run_id; second 200 with same run_id (no new run).

---

## TC-MT-001: Tenant isolation (Enterprise)
**Type**: API  
**Precondition**: MULTI_TENANT=true; jobs for tenant A and B.  
**Steps**: Request with key scoped to tenant A; GET /api/v1/jobs.  
**Expected**: Only jobs with tenant_id = A returned.

---

## TC-SEC-001: Unauthorized — missing API key
**Type**: API  
**Steps**: GET /api/v1/jobs without X-API-Key.  
**Expected**: 401.

---

## TC-SEC-002: RBAC — viewer cannot create job (Enterprise)
**Type**: API  
**Precondition**: Key with role viewer.  
**Steps**: POST /api/v1/jobs.  
**Expected**: 403.

---

## TC-AUDIT-001: Audit log on create job (Enterprise)
**Type**: Integration  
**Precondition**: AUDIT_LOG_ENABLED=true.  
**Steps**: POST /api/v1/jobs.  
**Expected**: audit_log table has record: action create_job, resource_type job, resource_id.

---

## TC-EVB-001: Publish event
**Type**: API + Integration  
**Precondition**: Broker (Kafka or RabbitMQ) running; BROKER_TYPE set.  
**Steps**: POST /api/v1/events/publish with topic and payload.  
**Expected**: 202; message visible in broker (consumer can receive).

---

## TC-EVB-002: Event Bus switch by env key — Kafka
**Type**: Integration  
**Precondition**: Kafka running; BROKER_TYPE=kafka, BROKER_KAFKA_ADDR set.  
**Steps**: Start API with env; POST /api/v1/events/publish; consume from Kafka topic.  
**Expected**: Message appears in Kafka; 202 from API.

---

## TC-EVB-003: Event Bus switch by env key — RabbitMQ
**Type**: Integration  
**Precondition**: RabbitMQ running; BROKER_TYPE=rabbitmq, BROKER_RABBIT_URL set.  
**Steps**: Start API with env; POST /api/v1/events/publish; consume from RabbitMQ queue.  
**Expected**: Message appears in RabbitMQ; 202 from API.

---

## TC-EVB-004: Event Bus — no broker (BROKER_TYPE empty)
**Type**: API  
**Precondition**: BROKER_TYPE not set or invalid.  
**Steps**: POST /api/v1/events/publish.  
**Expected**: 202; no broker connection (NoopBus); message_id may be empty.

---

## TC-EVB-005: Subscribe / consume
**Type**: Integration  
**Precondition**: Broker running; consumer registered.  
**Steps**: Publish event; consumer poll or receive.  
**Expected**: Consumer receives same payload (and optional trace_id).

---

## TC-HA-001: Health — DB down
**Type**: API  
**Precondition**: DB unavailable.  
**Steps**: GET /ready.  
**Expected**: 503.

---

## TC-HA-002: Health — OK
**Type**: API  
**Precondition**: API + DB up.  
**Steps**: GET /health, GET /ready.  
**Expected**: 200.
