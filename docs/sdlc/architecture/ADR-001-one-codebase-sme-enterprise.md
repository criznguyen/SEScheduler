# ADR-001: One Codebase — SME and Enterprise Tiers

## Status
Accepted

## Scope
Platform/infra, cross-cutting

## Context
Sản phẩm cần phục vụ cả dự án nhỏ (SME) và enterprise. Cần tránh hai codebase riêng hoặc fork; đồng thời không ép SME phải cấu hình phức tạp hoặc phụ thuộc Redis/Vault/cluster.

## Decision
- **Một codebase, một sản phẩm.** SME và Enterprise dùng cùng code.
- **SME-first default**: Cài xong chạy với tối thiểu config (DB + API_KEY). Không bắt buộc Redis, Vault, multi-tenant.
- **Enterprise = optional features**: Bật qua config (env hoặc config file) hoặc plan/tier: MULTI_TENANT, RBAC_ENABLED, DISTRIBUTED_LOCK, AUDIT_LOG_ENABLED, QUOTA_ENABLED. Khi tắt thì hành vi giống SME.
- **Không ép SME trả giá**: Code path enterprise không làm chậm hoặc phức tạp hóa đường đi SME (ví dụ không gửi tenant_id khi multi-tenant tắt).

## Consequences
- **Positive**: Một bản build, một bộ docs; nâng cấp từ SME lên Enterprise bằng config.
- **Negative**: Code phải có điều kiện (feature flags/config) cho từng tính năng; cần test cả hai mode.
