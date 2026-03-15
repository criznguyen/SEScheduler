package worker

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/theio/sescheduler/internal/store"
	"github.com/theio/sescheduler/internal/scheduler"
)

type Runner struct {
	store    *store.PostgresStore
	interval time.Duration
	mu       sync.Mutex
	active   map[uuid.UUID]struct{}
}

func NewRunner(store *store.PostgresStore, pollInterval time.Duration) *Runner {
	return &Runner{
		store:    store,
		interval: pollInterval,
		active:   make(map[uuid.UUID]struct{}),
	}
}

func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.pollAndRun(ctx)
		}
	}
}

func (r *Runner) pollAndRun(ctx context.Context) {
	due := time.Now().UTC()
	jobs, err := r.store.ListDueJobs(ctx, due, 50)
	if err != nil || len(jobs) == 0 {
		return
	}
	for _, j := range jobs {
		if !r.tryLock(j.ID) {
			continue
		}
		go func(job *store.Job) {
			defer r.unlock(job.ID)
			r.executeJob(ctx, job)
		}(j)
	}
}

func (r *Runner) tryLock(jobID uuid.UUID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.active[jobID]; ok {
		return false
	}
	r.active[jobID] = struct{}{}
	return true
}

func (r *Runner) unlock(jobID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.active, jobID)
}

func (r *Runner) executeJob(ctx context.Context, j *store.Job) {
	now := time.Now().UTC()
	run, err := r.store.CreateRun(ctx, j.ID, now, j.TenantID)
	if err != nil {
		return
	}
	err = r.store.UpdateRunStatus(ctx, run.ID, store.RunStatusRunning, &now, nil, nil)
	if err != nil {
		return
	}
	// HTTP callback
	err = callHTTP(ctx, j.HandlerConfig.URL, j.HandlerConfig.Method, j.HandlerConfig.Headers, j.TimeoutSeconds)
	finished := time.Now().UTC()
	if err != nil {
		msg := err.Error()
		_ = r.store.UpdateRunStatus(ctx, run.ID, store.RunStatusFailed, nil, &finished, &msg)
		// TODO: schedule retry if attempt < retry_max
		return
	}
	_ = r.store.UpdateRunStatus(ctx, run.ID, store.RunStatusSuccess, nil, &finished, nil)
	// Update next_run_at
	next, err := scheduler.NextRunAt(j, finished)
	if err == nil {
		_ = r.store.UpdateJobNextRun(ctx, j.ID, next)
	}
}
