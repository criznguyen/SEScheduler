# ADR-004: Distributed Lock — Optional (In-Process / Postgres / Redis)

## Status
Accepted

## Scope
Backend, platform/infra

## Context
Khi nhiều Worker instance, mỗi job chỉ được thực thi bởi một Worker tại một thời điểm. SME chạy 1 Worker thì in-process lock đủ.

## Decision
- **SME default**: DISTRIBUTED_LOCK=none hoặc single-worker; **1 Worker**, lock **in-process** (mutex per job_id).
- **Enterprise**: DISTRIBUTED_LOCK=postgres (advisory lock) hoặc redis. Khi > 1 Worker bắt buộc bật distributed lock.
- **Leader election**: Tùy chọn — có thể chạy mô hình "chỉ một Worker active" (leader) hoặc N Worker với lock theo từng job (recommended để scale).

## Consequences
- **Positive**: SME không cần Redis; Enterprise dùng Postgres advisory lock hoặc Redis nếu đã có.
- **Negative**: Hai code path lock; cần test cả in-process và distributed.
