-- Core: jobs and runs (SME + Enterprise)
CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    schedule VARCHAR(255),
    schedule_type VARCHAR(20) NOT NULL DEFAULT 'cron',
    interval_seconds INT,
    timezone VARCHAR(64) NOT NULL DEFAULT 'UTC',
    handler_type VARCHAR(32) NOT NULL DEFAULT 'http',
    handler_config JSONB NOT NULL DEFAULT '{}',
    timeout_seconds INT NOT NULL DEFAULT 300,
    retry_max INT NOT NULL DEFAULT 3,
    retry_backoff_type VARCHAR(20) NOT NULL DEFAULT 'exponential',
    retry_backoff_seconds INT NOT NULL DEFAULT 60,
    overlap_policy VARCHAR(20) NOT NULL DEFAULT 'skip',
    next_run_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    tenant_id VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jobs_next_run_status ON jobs(next_run_at) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_jobs_tenant_status ON jobs(tenant_id, status) WHERE tenant_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    scheduled_at TIMESTAMPTZ NOT NULL,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    attempt INT NOT NULL DEFAULT 1,
    error_message TEXT,
    trace_id VARCHAR(64),
    tenant_id VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_runs_job_created ON runs(job_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_runs_tenant_created ON runs(tenant_id, created_at DESC) WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_runs_status ON runs(status);
