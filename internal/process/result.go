package process

import "time"

type Result struct {
	ExitCode   int
	Duration   time.Duration
	StderrTail string
}
