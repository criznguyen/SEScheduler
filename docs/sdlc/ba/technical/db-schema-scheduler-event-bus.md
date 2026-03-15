# DB Schema: Scheduler Service & Event Bus

**Database**: PostgreSQL

---

## Core (SME + Enterprise)

### jobs
| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | default gen_random_uuid() |
| name | VARCHAR(255) | |
| schedule | VARCHAR(255) | cron expression or null if interval |
| schedule_type | VARCHAR(20) | 'cron' \| 'interval' |
| interval_seconds | INT | when schedule_type = interval |
| timezone | VARCHAR(64) | default 'UTC' |
| handler_type | VARCHAR(32) | 'http', later: script, container, queue |
| handler_config | JSONB | url, method, headers for http |
| timeout_seconds | INT | default 300 |
| retry_max | INT | default 3 |
| retry_backoff_type | VARCHAR(20) | 'fixed' \| 'exponential' |
| retry_backoff_seconds | INT | |
| overlap_policy | VARCHAR(20) | 'skip' \| 'queue' \| 'parallel' |
| next_run_at | TIMESTAMPTZ | |
| status | VARCHAR(20) | 'active' \| 'paused' \| 'deleted' |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |
| tenant_id | VARCHAR(255) | NULL for SME; required when MULTI_TENANT |

**Indexes**: (tenant_id, status, next_run_at), (tenant_id, id), (status, next_run_at) for worker poll.

### runs
| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| job_id | UUID FK(jobs.id) | |
| status | VARCHAR(20) | 'pending' \| 'running' \| 'success' \| 'failed' |
| scheduled_at | TIMESTAMPTZ | |
| started_at | TIMESTAMPTZ | |
| finished_at | TIMESTAMPTZ | |
| attempt | INT | |
| error_message | TEXT | |
| trace_id | VARCHAR(64) | for tracing (Enterprise) |
| created_at | TIMESTAMPTZ | |
| tenant_id | VARCHAR(255) | NULL for SME; denormalized from job |

**Indexes**: (job_id, created_at), (tenant_id, created_at), (status), (scheduled_at).  
**Retention**: Optional TTL/cleanup when E-DAT-1; archive or delete old runs.

---

## Enterprise (optional tables; created when feature enabled)

### api_keys
| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| key_hash | VARCHAR(255) | hashed key, never store plaintext |
| name | VARCHAR(255) | |
| scope | VARCHAR(64) | optional |
| tenant_id | VARCHAR(255) | NULL = global |
| role | VARCHAR(32) | 'admin' \| 'operator' \| 'viewer' \| 'tenant_admin' |
| revoked_at | TIMESTAMPTZ | NULL = active |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

**Index**: (key_hash), (tenant_id).

### audit_log
| Column | Type | Notes |
|--------|------|-------|
| id | BIGSERIAL PK | |
| actor_type | VARCHAR(20) | 'api_key' \| 'user' |
| actor_id | VARCHAR(255) | key id or user id |
| tenant_id | VARCHAR(255) | |
| action | VARCHAR(64) | create_job, update_job, delete_job, trigger_run, ... |
| resource_type | VARCHAR(32) | 'job', 'run', ... |
| resource_id | VARCHAR(255) | |
| request_id | VARCHAR(64) | |
| ip | VARCHAR(45) | |
| created_at | TIMESTAMPTZ | |

**Index**: (tenant_id, created_at), (actor_id, created_at), (resource_type, resource_id).

### idempotency_store
| Column | Type | Notes |
|--------|------|-------|
| idempotency_key | VARCHAR(255) PK | job_id + scheduled_at or client key |
| run_id | UUID | FK to runs |
| created_at | TIMESTAMPTZ | TTL for cleanup |

**Index**: (created_at) for retention cleanup.

### tenant_quotas (optional)
| Column | Type | Notes |
|--------|------|-------|
| tenant_id | VARCHAR(255) PK | |
| max_jobs | INT | |
| max_runs_per_hour | INT | |
| max_concurrent_runs | INT | |
| updated_at | TIMESTAMPTZ | |

---

## Lock (Postgres advisory lock)

- Worker: `SELECT pg_try_advisory_lock(hashtext(job_id::text))` before execute; `pg_advisory_unlock` after.
- Alternative: dedicated lock table with (job_id, locked_until) and conditional update.

---

## Migrations

- Versioned migrations (e.g. V1__core_jobs_runs.sql, V2__api_keys.sql, V3__audit_log.sql, V4__idempotency.sql).
- Tenant columns nullable; when MULTI_TENANT enabled, new jobs require tenant_id (application enforcement).
