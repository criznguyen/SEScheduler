package scheduler

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/theio/sescheduler/internal/store"
)

// NextRunAt computes the next run time for a job from now (or from a given time).
func NextRunAt(j *store.Job, from time.Time) (time.Time, error) {
	switch j.ScheduleType {
	case store.ScheduleCron:
		loc, err := time.LoadLocation(j.Timezone)
		if err != nil {
			loc = time.UTC
		}
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		sched, err := parser.Parse(j.Schedule)
		if err != nil {
			return time.Time{}, fmt.Errorf("cron parse: %w", err)
		}
		return sched.Next(from.In(loc)), nil
	case store.ScheduleInterval:
		if j.IntervalSeconds == nil || *j.IntervalSeconds <= 0 {
			return time.Time{}, fmt.Errorf("interval_seconds required for interval schedule")
		}
		return from.Add(time.Duration(*j.IntervalSeconds) * time.Second), nil
	default:
		return time.Time{}, fmt.Errorf("unknown schedule_type: %s", j.ScheduleType)
	}
}
