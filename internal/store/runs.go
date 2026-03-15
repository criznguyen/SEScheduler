package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) CreateRun(ctx context.Context, jobID uuid.UUID, scheduledAt time.Time, tenantID *string) (*Run, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO runs (job_id, status, scheduled_at, tenant_id)
		VALUES ($1, 'pending', $2, $3)
		RETURNING id, job_id, status, scheduled_at, started_at, finished_at, attempt, error_message, trace_id, tenant_id, created_at
	`, jobID, scheduledAt, tenantID)
	return scanRun(row)
}

func (s *PostgresStore) GetRun(ctx context.Context, id uuid.UUID) (*Run, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, job_id, status, scheduled_at, started_at, finished_at, attempt, error_message, trace_id, tenant_id, created_at
		FROM runs WHERE id = $1
	`, id)
	return scanRun(row)
}

func (s *PostgresStore) ListRuns(ctx context.Context, f ListRunsFilter) ([]*Run, error) {
	q := `
		SELECT id, job_id, status, scheduled_at, started_at, finished_at, attempt, error_message, trace_id, tenant_id, created_at
		FROM runs WHERE 1=1
	`
	args := []interface{}{}
	n := 0
	if f.JobID != nil {
		n++
		q += fmt.Sprintf(" AND job_id = $%d", n)
		args = append(args, *f.JobID)
	}
	if f.Status != nil {
		n++
		q += fmt.Sprintf(" AND status = $%d", n)
		args = append(args, *f.Status)
	}
	if f.TenantID != nil {
		n++
		q += fmt.Sprintf(" AND tenant_id = $%d", n)
		args = append(args, *f.TenantID)
	}
	if f.From != nil {
		n++
		q += fmt.Sprintf(" AND created_at >= $%d", n)
		args = append(args, *f.From)
	}
	if f.To != nil {
		n++
		q += fmt.Sprintf(" AND created_at <= $%d", n)
		args = append(args, *f.To)
	}
	q += " ORDER BY created_at DESC"
	limit, offset := 20, 0
	if f.Limit > 0 {
		limit = f.Limit
	}
	if f.Offset > 0 {
		offset = f.Offset
	}
	n++
	q += fmt.Sprintf(" LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *PostgresStore) UpdateRunStatus(ctx context.Context, id uuid.UUID, status RunStatus, startedAt, finishedAt *time.Time, errMsg *string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE runs SET status = $1, started_at = COALESCE($2, started_at), finished_at = COALESCE($3, finished_at), error_message = $4
		WHERE id = $5
	`, status, startedAt, finishedAt, errMsg, id)
	return err
}

func (s *PostgresStore) ListDueJobs(ctx context.Context, dueBefore time.Time, limit int) ([]*Job, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy,
			next_run_at, status, tenant_id, created_at, updated_at
		FROM jobs
		WHERE status = 'active' AND next_run_at IS NOT NULL AND next_run_at <= $1
		ORDER BY next_run_at ASC
		LIMIT $2
	`, dueBefore, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Job
	for rows.Next() {
		j, err := scanJobRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

func scanRun(row pgx.Row) (*Run, error) {
	var r Run
	var startedAt, finishedAt *time.Time
	var errMsg, traceID, tenantID *string
	err := row.Scan(
		&r.ID, &r.JobID, &r.Status, &r.ScheduledAt, &startedAt, &finishedAt,
		&r.Attempt, &errMsg, &traceID, &tenantID, &r.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.StartedAt = startedAt
	r.FinishedAt = finishedAt
	r.ErrorMessage = errMsg
	r.TraceID = traceID
	r.TenantID = tenantID
	return &r, nil
}
