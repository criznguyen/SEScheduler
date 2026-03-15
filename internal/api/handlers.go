package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/theio/sescheduler/internal/events"
	"github.com/theio/sescheduler/internal/scheduler"
	"github.com/theio/sescheduler/internal/store"
)

type Handlers struct {
	Store    *store.PostgresStore
	EventBus events.EventBus
	cfg      *APIConfig
}

type APIConfig struct {
	APIKey string
}

func NewHandlers(store *store.PostgresStore, eventBus events.EventBus, apiKey string) *Handlers {
	return &Handlers{Store: store, EventBus: eventBus, cfg: &APIConfig{APIKey: apiKey}}
}

type CreateJobRequest struct {
	Name                 string            `json:"name"`
	Schedule             string            `json:"schedule"`
	ScheduleType         string            `json:"schedule_type"`
	IntervalSeconds      *int              `json:"interval_seconds"`
	Timezone             string            `json:"timezone"`
	Handler              HandlerRequest    `json:"handler"`
	TimeoutSeconds       int               `json:"timeout_seconds"`
	RetryPolicy          *RetryPolicyReq   `json:"retry_policy"`
	OverlapPolicy        string            `json:"overlap_policy"`
	TenantID             *string           `json:"tenant_id,omitempty"`
}

type HandlerRequest struct {
	Type    string            `json:"type"`
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers,omitempty"`
}

type RetryPolicyReq struct {
	MaxRetries      int    `json:"max_retries"`
	BackoffType     string `json:"backoff_type"`
	BackoffSeconds  int    `json:"backoff_seconds"`
}

func (h *Handlers) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req CreateJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "validation", "name is required")
		return
	}
	scheduleType := store.ScheduleCron
	if req.ScheduleType == "interval" {
		scheduleType = store.ScheduleInterval
	}
	overlap := store.OverlapSkip
	switch req.OverlapPolicy {
	case "queue":
		overlap = store.OverlapQueue
	case "parallel":
		overlap = store.OverlapParallel
	}
	timeout := 300
	if req.TimeoutSeconds > 0 {
		timeout = req.TimeoutSeconds
	}
	retryMax, backoffType, backoffSec := 3, "exponential", 60
	if req.RetryPolicy != nil {
		if req.RetryPolicy.MaxRetries > 0 {
			retryMax = req.RetryPolicy.MaxRetries
		}
		if req.RetryPolicy.BackoffType != "" {
			backoffType = req.RetryPolicy.BackoffType
		}
		if req.RetryPolicy.BackoffSeconds > 0 {
			backoffSec = req.RetryPolicy.BackoffSeconds
		}
	}
	handlerType := "http"
	handlerURL := ""
	handlerMethod := "POST"
	if req.Handler.URL != "" {
		handlerURL = req.Handler.URL
	}
	if req.Handler.Method != "" {
		handlerMethod = req.Handler.Method
	}
	if req.Timezone == "" {
		req.Timezone = "UTC"
	}

	in := store.CreateJobInput{
		Name:                req.Name,
		Schedule:            req.Schedule,
		ScheduleType:        scheduleType,
		IntervalSeconds:     req.IntervalSeconds,
		Timezone:            req.Timezone,
		HandlerType:         handlerType,
		HandlerConfig:       store.HandlerConfig{URL: handlerURL, Method: handlerMethod, Headers: req.Handler.Headers},
		TimeoutSeconds:      timeout,
		RetryMax:            retryMax,
		RetryBackoffType:    backoffType,
		RetryBackoffSeconds: backoffSec,
		OverlapPolicy:       overlap,
		TenantID:            req.TenantID,
	}
	job, err := h.Store.CreateJob(r.Context(), in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	if next, err := scheduler.NextRunAt(job, time.Now().UTC()); err == nil {
		_ = h.Store.UpdateJobNextRun(r.Context(), job.ID, next)
		job.NextRunAt = &next
	}
	writeJSON(w, http.StatusCreated, jobResponse(job))
}

func (h *Handlers) GetJob(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid job id")
		return
	}
	job, err := h.Store.GetJob(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "job not found")
		return
	}
	writeJSON(w, http.StatusOK, jobResponse(job))
}

func (h *Handlers) ListJobs(w http.ResponseWriter, r *http.Request) {
	var f store.ListJobsFilter
	f.Limit = parseInt(r.URL.Query().Get("limit"), 20)
	f.Offset = parseInt(r.URL.Query().Get("offset"), 0)
	if s := r.URL.Query().Get("status"); s != "" {
		st := store.JobStatus(s)
		f.Status = &st
	}
	if t := r.URL.Query().Get("tenant_id"); t != "" {
		f.TenantID = &t
	}
	jobs, err := h.Store.ListJobs(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	list := make([]interface{}, 0, len(jobs))
	for _, j := range jobs {
		list = append(list, jobResponse(j))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"jobs": list, "limit": f.Limit, "offset": f.Offset})
}

func (h *Handlers) UpdateJob(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid job id")
		return
	}
	var req CreateJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	// Same mapping as CreateJob
	scheduleType := store.ScheduleCron
	if req.ScheduleType == "interval" {
		scheduleType = store.ScheduleInterval
	}
	overlap := store.OverlapSkip
	switch req.OverlapPolicy {
	case "queue":
		overlap = store.OverlapQueue
	case "parallel":
		overlap = store.OverlapParallel
	}
	timeout, retryMax, backoffType, backoffSec := 300, 3, "exponential", 60
	if req.TimeoutSeconds > 0 {
		timeout = req.TimeoutSeconds
	}
	if req.RetryPolicy != nil {
		if req.RetryPolicy.MaxRetries > 0 {
			retryMax = req.RetryPolicy.MaxRetries
		}
		if req.RetryPolicy.BackoffType != "" {
			backoffType = req.RetryPolicy.BackoffType
		}
		if req.RetryPolicy.BackoffSeconds > 0 {
			backoffSec = req.RetryPolicy.BackoffSeconds
		}
	}
	if req.Timezone == "" {
		req.Timezone = "UTC"
	}
	in := store.CreateJobInput{
		Name:                req.Name,
		Schedule:            req.Schedule,
		ScheduleType:        scheduleType,
		IntervalSeconds:     req.IntervalSeconds,
		Timezone:            req.Timezone,
		HandlerType:         "http",
		HandlerConfig:       store.HandlerConfig{URL: req.Handler.URL, Method: req.Handler.Method, Headers: req.Handler.Headers},
		TimeoutSeconds:      timeout,
		RetryMax:            retryMax,
		RetryBackoffType:    backoffType,
		RetryBackoffSeconds: backoffSec,
		OverlapPolicy:       overlap,
		TenantID:            req.TenantID,
	}
	job, err := h.Store.UpdateJob(r.Context(), id, in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	if next, err := scheduler.NextRunAt(job, time.Now().UTC()); err == nil {
		_ = h.Store.UpdateJobNextRun(r.Context(), job.ID, next)
		job.NextRunAt = &next
	}
	writeJSON(w, http.StatusOK, jobResponse(job))
}

func (h *Handlers) DeleteJob(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid job id")
		return
	}
	if err := h.Store.DeleteJob(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ListRuns(w http.ResponseWriter, r *http.Request) {
	var f store.ListRunsFilter
	f.Limit = parseInt(r.URL.Query().Get("limit"), 20)
	f.Offset = parseInt(r.URL.Query().Get("offset"), 0)
	if j := r.URL.Query().Get("job_id"); j != "" {
		if id, err := uuid.Parse(j); err == nil {
			f.JobID = &id
		}
	}
	if s := r.URL.Query().Get("status"); s != "" {
		st := store.RunStatus(s)
		f.Status = &st
	}
	if t := r.URL.Query().Get("tenant_id"); t != "" {
		f.TenantID = &t
	}
	runs, err := h.Store.ListRuns(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	list := make([]interface{}, 0, len(runs))
	for _, run := range runs {
		list = append(list, runResponse(run))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"runs": list, "limit": f.Limit, "offset": f.Offset})
}

func (h *Handlers) GetRun(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid run id")
		return
	}
	run, err := h.Store.GetRun(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "run not found")
		return
	}
	writeJSON(w, http.StatusOK, runResponse(run))
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *Handlers) Ready(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.Health(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "unhealthy", "database unavailable")
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

type PublishEventRequest struct {
	Topic   string          `json:"topic"`
	Payload json.RawMessage `json:"payload"`
	Key     string          `json:"key,omitempty"`
}

func (h *Handlers) PublishEvent(w http.ResponseWriter, r *http.Request) {
	var req PublishEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Topic == "" {
		writeError(w, http.StatusBadRequest, "validation", "topic is required")
		return
	}
	payload := req.Payload
	if payload == nil {
		payload = []byte("{}")
	}
	msgID, err := h.EventBus.Publish(r.Context(), req.Topic, payload, req.Key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "publish_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message_id": msgID})
}

func jobResponse(j *store.Job) map[string]interface{} {
	res := map[string]interface{}{
		"id":                   j.ID.String(),
		"name":                 j.Name,
		"schedule":             j.Schedule,
		"schedule_type":        string(j.ScheduleType),
		"timezone":             j.Timezone,
		"handler":              map[string]interface{}{"type": j.HandlerType, "url": j.HandlerConfig.URL, "method": j.HandlerConfig.Method},
		"timeout_seconds":      j.TimeoutSeconds,
		"retry_max":            j.RetryMax,
		"overlap_policy":       string(j.OverlapPolicy),
		"status":               string(j.Status),
		"created_at":           j.CreatedAt.Format(time.RFC3339),
		"updated_at":           j.UpdatedAt.Format(time.RFC3339),
	}
	if j.NextRunAt != nil {
		res["next_run_at"] = j.NextRunAt.Format(time.RFC3339)
	}
	if j.TenantID != nil {
		res["tenant_id"] = *j.TenantID
	}
	return res
}

func runResponse(r *store.Run) map[string]interface{} {
	res := map[string]interface{}{
		"id":           r.ID.String(),
		"job_id":       r.JobID.String(),
		"status":       string(r.Status),
		"scheduled_at": r.ScheduledAt.Format(time.RFC3339),
		"attempt":      r.Attempt,
		"created_at":   r.CreatedAt.Format(time.RFC3339),
	}
	if r.StartedAt != nil {
		res["started_at"] = r.StartedAt.Format(time.RFC3339)
	}
	if r.FinishedAt != nil {
		res["finished_at"] = r.FinishedAt.Format(time.RFC3339)
	}
	if r.ErrorMessage != nil {
		res["error_message"] = *r.ErrorMessage
	}
	if r.TraceID != nil {
		res["trace_id"] = *r.TraceID
	}
	if r.TenantID != nil {
		res["tenant_id"] = *r.TenantID
	}
	return res
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}

func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return def
	}
	if n > 100 {
		n = 100
	}
	return n
}
