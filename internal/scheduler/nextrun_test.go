package scheduler

import (
	"testing"
	"time"

	"github.com/theio/sescheduler/internal/store"
)

func TestNextRunAt_Cron(t *testing.T) {
	j := &store.Job{
		ScheduleType: store.ScheduleCron,
		Schedule:     "0 * * * *",
		Timezone:     "UTC",
	}
	from := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
	next, err := NextRunAt(j, from)
	if err != nil {
		t.Fatal(err)
	}
	if next.Hour() != 11 || next.Minute() != 0 {
		t.Errorf("expected 11:00, got %v", next)
	}
}

func TestNextRunAt_Interval(t *testing.T) {
	sec := 3600
	j := &store.Job{
		ScheduleType:    store.ScheduleInterval,
		IntervalSeconds: &sec,
	}
	from := time.Date(2025, 3, 15, 10, 0, 0, 0, time.UTC)
	next, err := NextRunAt(j, from)
	if err != nil {
		t.Fatal(err)
	}
	expect := from.Add(3600 * time.Second)
	if !next.Equal(expect) {
		t.Errorf("expected %v, got %v", expect, next)
	}
}

func TestNextRunAt_IntervalNil(t *testing.T) {
	j := &store.Job{
		ScheduleType: store.ScheduleInterval,
		IntervalSeconds: nil,
	}
	_, err := NextRunAt(j, time.Now())
	if err == nil {
		t.Error("expected error for nil interval_seconds")
	}
}
