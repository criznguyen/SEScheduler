package store

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ScheduleType string
type OverlapPolicy string
type JobStatus string
type RunStatus string

const (
	ScheduleCron     ScheduleType = "cron"
	ScheduleInterval ScheduleType = "interval"
	OverlapSkip      OverlapPolicy = "skip"
	OverlapQueue     OverlapPolicy = "queue"
	OverlapParallel  OverlapPolicy = "parallel"
	JobStatusActive  JobStatus = "active"
	JobStatusPaused  JobStatus = "paused"
	RunStatusPending RunStatus = "pending"
	RunStatusRunning RunStatus = "running"
	RunStatusSuccess RunStatus = "success"
	RunStatusFailed  RunStatus = "failed"
)

type HandlerConfig struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers,omitempty"`
}

func (h *HandlerConfig) MarshalJSON() ([]byte, error) {
	if h == nil {
		return []byte("{}"), nil
	}
	type alias HandlerConfig
	return json.Marshal((*alias)(h))
}

type Job struct {
	ID                   uuid.UUID
	Name                 string
	Schedule             string
	ScheduleType         ScheduleType
	IntervalSeconds      *int
	Timezone             string
	HandlerType          string
	HandlerConfig        HandlerConfig
	TimeoutSeconds       int
	RetryMax             int
	RetryBackoffType     string
	RetryBackoffSeconds  int
	OverlapPolicy        OverlapPolicy
	NextRunAt            *time.Time
	Status               JobStatus
	TenantID             *string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type Run struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	Status      RunStatus
	ScheduledAt time.Time
	StartedAt   *time.Time
	FinishedAt  *time.Time
	Attempt     int
	ErrorMessage *string
	TraceID     *string
	TenantID    *string
	CreatedAt   time.Time
}

type CreateJobInput struct {
	Name                 string
	Schedule             string
	ScheduleType         ScheduleType
	IntervalSeconds      *int
	Timezone             string
	HandlerType          string
	HandlerConfig       HandlerConfig
	TimeoutSeconds       int
	RetryMax             int
	RetryBackoffType     string
	RetryBackoffSeconds  int
	OverlapPolicy        OverlapPolicy
	TenantID             *string
}

type ListJobsFilter struct {
	Status   *JobStatus
	TenantID *string
	Limit    int
	Offset   int
}

type ListRunsFilter struct {
	JobID    *uuid.UUID
	Status   *RunStatus
	TenantID *string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}
