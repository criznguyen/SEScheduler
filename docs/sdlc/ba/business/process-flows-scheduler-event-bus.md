# Process Flows: Scheduler Service & Event Bus

## 1. Tạo Job (Create Job)

```
[Client] --> API (API Key) --> Validate Key
                --> (Enterprise) Validate RBAC, Tenant, Quota
                --> Validate Schedule + URL (SSRF allowlist nếu bật)
                --> DB: Insert job
                --> (Enterprise) Audit log
                --> Response 201 + job id
```

**SME**: Validate Key = so sánh với env API_KEY; không tenant, không quota.  
**Enterprise**: Key từ DB/vault; RBAC; tenant_id từ key/header; quota check; audit log.

---

## 2. Worker Thực thi Job (Execute Scheduled Job)

```
[Worker] --> Query jobs due (next run <= now)
         --> For each job:
              --> Acquire lock (in-process SME / distributed Enterprise)
              --> Check idempotency (Enterprise): nếu đã success → skip
              --> Validate handler URL (allowlist nếu bật)
              --> HTTP call handler (timeout per job)
              --> On success: Save run success; set next_run; (Enterprise) store idempotency
              --> On fail: Save run failed; schedule retry (retry_count, backoff) hoặc final fail
              --> Release lock
```

**Overlap policy**: skip = không chạy nếu đang chạy; queue = xếp hàng; parallel = cho phép song song (cấu hình).

---

## 3. List Jobs / List Runs

```
[Client] --> API (API Key) --> Validate Key (+ RBAC, tenant)
         --> DB: Select jobs/runs (filter tenant, status, time range)
         --> Pagination (limit, offset)
         --> Response 200 + list + meta
```

---

## 4. Publish Event (Event Bus)

```
[Client/Service] --> API Publish (topic, payload) --> Validate Key (+ rate limit)
                 --> Resolve EventBus by BROKER_TYPE (kafka | rabbitmq | noop)
                 --> Map topic to broker (Kafka topic / RabbitMQ exchange+key)
                 --> Broker.publish()
                 --> Response 202 + message_id (or offset)
```

**Env key**: `BROKER_TYPE=kafka` → Kafka; `BROKER_TYPE=rabbitmq` → RabbitMQ; không set = NoopBus. Cả Kafka và RabbitMQ phải được implement.

---

## 5. Subscribe / Consume Event (Event Bus)

```
[Consumer] --> Resolve EventBus by BROKER_TYPE
           --> Subscribe(topic) --> Broker consumer (Kafka consumer group / RabbitMQ queue)
           --> On message:
                --> (Enterprise) Attach trace_id, structured log
                --> Deliver payload to client / callback
                --> Ack (or Nack) to broker
```

---

## 6. Health Check

```
[Probe] --> GET /health (or /live, /ready)
         --> Check DB: SELECT 1
         --> (Nếu dùng broker) Check broker connection
         --> 200 OK or 503 Service Unavailable
```

---

## 7. Enterprise: Audit Trail (khi bật)

```
[Mutating API] --> After successful mutation
                --> Write audit record: actor (key/user), action, resource_type, resource_id, tenant_id, timestamp, IP, request_id
                --> Store (DB table or dedicated store)
                --> Query/export for SIEM, compliance
```

---

## Handoff to Architect

- Input: FRS + process flows trên; SME vs Enterprise matrix.
- Output mong đợi: System context, container diagram, ADRs, tech stack (DB, broker, lock), cross-cutting (auth, audit, tracing) → docs/sdlc/architecture/.
