# ADR-005: Authentication — API Key; RBAC Optional

## Status
Accepted

## Scope
Backend, cross-cutting

## Context
SME cần đơn giản (1 key); Enterprise cần đa key, thu hồi, RBAC (admin, operator, viewer, tenant-admin).

## Decision
- **SME**: Một **API key** từ env (API_KEY); so sánh với header/query; không lưu DB. HTTPS khuyến nghị.
- **Enterprise**: **Đa API key** lưu DB (hoặc vault); key có metadata (name, scope, tenant, role). RBAC khi RBAC_ENABLED=true: admin, operator, viewer, tenant-admin. Secret không lưu plaintext (hash; secret manager cho credential).
- **Audit**: Khi AUDIT_LOG_ENABLED=true ghi audit (actor, action, resource, tenant, timestamp, IP, request_id).

## Consequences
- **Positive**: Một header (e.g. X-API-Key hoặc Authorization) cho cả hai; RBAC chỉ áp dụng khi bật.
- **Negative**: Logic auth có nhánh SME vs Enterprise; cần test từng mode.
