package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) CreateJob(ctx context.Context, in CreateJobInput) (*Job, error) {
	cfg, _ := json.Marshal(in.HandlerConfig)
	row := s.pool.QueryRow(ctx, `
		INSERT INTO jobs (
			name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy, tenant_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy,
			next_run_at, status, tenant_id, created_at, updated_at
	`,
		in.Name, in.Schedule, in.ScheduleType, in.IntervalSeconds, in.Timezone,
		in.HandlerType, cfg, in.TimeoutSeconds, in.RetryMax,
		in.RetryBackoffType, in.RetryBackoffSeconds, in.OverlapPolicy, in.TenantID,
	)
	return scanJob(row)
}

func (s *PostgresStore) GetJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy,
			next_run_at, status, tenant_id, created_at, updated_at
		FROM jobs WHERE id = $1
	`, id)
	return scanJob(row)
}

func (s *PostgresStore) ListJobs(ctx context.Context, f ListJobsFilter) ([]*Job, error) {
	q := `
		SELECT id, name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy,
			next_run_at, status, tenant_id, created_at, updated_at
		FROM jobs WHERE 1=1
	`
	args := []interface{}{}
	n := 0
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

func (s *PostgresStore) UpdateJob(ctx context.Context, id uuid.UUID, in CreateJobInput) (*Job, error) {
	cfg, _ := json.Marshal(in.HandlerConfig)
	row := s.pool.QueryRow(ctx, `
		UPDATE jobs SET
			name = $1, schedule = $2, schedule_type = $3, interval_seconds = $4, timezone = $5,
			handler_type = $6, handler_config = $7, timeout_seconds = $8, retry_max = $9,
			retry_backoff_type = $10, retry_backoff_seconds = $11, overlap_policy = $12,
			tenant_id = $13, updated_at = NOW()
		WHERE id = $14
		RETURNING id, name, schedule, schedule_type, interval_seconds, timezone,
			handler_type, handler_config, timeout_seconds, retry_max,
			retry_backoff_type, retry_backoff_seconds, overlap_policy,
			next_run_at, status, tenant_id, created_at, updated_at
	`,
		in.Name, in.Schedule, in.ScheduleType, in.IntervalSeconds, in.Timezone,
		in.HandlerType, cfg, in.TimeoutSeconds, in.RetryMax,
		in.RetryBackoffType, in.RetryBackoffSeconds, in.OverlapPolicy, in.TenantID, id,
	)
	return scanJob(row)
}

func (s *PostgresStore) DeleteJob(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM jobs WHERE id = $1", id)
	return err
}

func (s *PostgresStore) UpdateJobNextRun(ctx context.Context, id uuid.UUID, nextRunAt interface{}) error {
	_, err := s.pool.Exec(ctx, "UPDATE jobs SET next_run_at = $1, updated_at = NOW() WHERE id = $2", nextRunAt, id)
	return err
}

type rowScanner interface{ Scan(dest ...any) error }

func scanJob(row pgx.Row) (*Job, error) {
	return scanJobRow(row)
}

func scanJobRow(r rowScanner) (*Job, error) {
	var j Job
	var schedule, scheduleType, timezone, handlerType string
	var handlerConfig []byte
	var nextRunAt *time.Time
	var tenantID *string
	err := r.Scan(
		&j.ID, &j.Name, &schedule, &scheduleType, &j.IntervalSeconds, &timezone,
		&handlerType, &handlerConfig, &j.TimeoutSeconds, &j.RetryMax,
		&j.RetryBackoffType, &j.RetryBackoffSeconds, &j.OverlapPolicy,
		&nextRunAt, &j.Status, &tenantID, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	j.Schedule = schedule
	j.ScheduleType = ScheduleType(scheduleType)
	j.Timezone = timezone
	j.HandlerType = handlerType
	j.NextRunAt = nextRunAt
	j.TenantID = tenantID
	_ = json.Unmarshal(handlerConfig, &j.HandlerConfig)
	return &j, nil
}
