# System Context: Scheduler Service & Event Bus

## C4 Level 1 — System Context

```
                    +------------------+
                    |   Developers /   |
                    |   Operators      |
                    |   (API clients)  |
                    +--------+---------+
                             |
                             | HTTPS (API Key)
                             v
+------------------------------------------------------------------+
|                     Scheduler & Event Bus System                   |
|  - Job CRUD, list jobs/runs, health                                |
|  - Publish / Subscribe events (Kafka or RabbitMQ)                  |
|  - SME: single API key, 1 Worker; Enterprise: multi-tenant, RBAC  |
+------------------------------------------------------------------+
        |                    |                      |
        |                    |                      |
        v                    v                      v
+-------------+    +----------------+    +----------------------+
|  Database   |    | Message Broker |    | External HTTP        |
|  (Postgres) |    | (Kafka /       |    | (Job handlers,       |
|  Job store  |    |  RabbitMQ)     |    |  callbacks)          |
+-------------+    +----------------+    +----------------------+
```

## Actors
- **Developers / Operators**: Gọi REST API để tạo/sửa job, list runs, publish event; đăng ký consumer (Event Bus).
- **Worker (internal)**: Process nội bộ đọc job từ DB, acquire lock, gọi handler, ghi run.
- **External services**: HTTP handler nhận callback khi job chạy; consumer nhận event từ broker.

## External systems
- **Database**: Lưu job, run, (optional) API keys, audit, idempotency.
- **Message broker**: Kafka hoặc RabbitMQ — Event Bus backend.
- **Job handlers**: URL HTTP (allowlist khi bật SSRF protection).

## Boundaries
- Một codebase; deployment có thể 1 container (SME: API+Worker cùng process) hoặc tách API và Worker (Enterprise).
- Event Bus: cùng hệ thống cung cấp API Publish/Subscribe; broker là dependency bên ngoài.
