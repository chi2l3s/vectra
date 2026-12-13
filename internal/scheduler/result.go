package scheduler

import (
	"fmt"
	"time"
)

type Status string

const (
	Pending   Status = "pending"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Canceled  Status = "canceled"
	Skipped   Status = "skipped"
)

type TaskResult struct {
	Status   Status
	Duration time.Duration
	Err      error
}

type Result struct {
	Tasks map[string]TaskResult
}

type TaskError struct {
	ID    string
	Cause error
}

func (e *TaskError) Error() string {
	return fmt.Sprintf(
		"task %q: %v",
		e.ID,
		e.Cause,
	)
}

func (e *TaskError) Unwrap() error {
	return e.Cause
}
