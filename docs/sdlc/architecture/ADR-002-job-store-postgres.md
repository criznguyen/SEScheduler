# ADR-002: Job Store — PostgreSQL

## Status
Accepted

## Scope
Backend, platform/infra

## Context
Cần lưu job definition, run history, (optional) API keys, audit, idempotency. SME không bắt buộc Redis; Enterprise cần HA và có thể dùng advisory lock.

## Decision
- **PostgreSQL** làm job store chính: jobs, runs, (khi bật) api_keys, audit_log, idempotency_store.
- **Distributed lock (Enterprise)**: Hỗ trợ **PostgreSQL advisory lock** (pg_try_advisory_lock) khi DISTRIBUTED_LOCK=postgres; không bắt buộc Redis. Redis lock optional khi đã có Redis (DISTRIBUTED_LOCK=redis).
- **Migrations**: Schema versioned (e.g. Flyway/Liquibase hoặc SQL migrations); rolling, backward compatible.

## Consequences
- **Positive**: Một DB cho SME; advisory lock không thêm dependency; HA qua primary-replica.
- **Negative**: Lock scale theo connection; nhiều Worker cần connection pooling. Redis option cho team đã có Redis.
