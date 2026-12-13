package scheduler

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/chi2l3s/vectra/internal/pipeline"
)

type completion struct {
	id       string
	duration time.Duration
	err      error
	release  func()
}

func execute(
	ctx context.Context,
	task pipeline.Task,
	release func(),
	done chan<- completion,
) {
	start := time.Now()

	var err error

	returned := false

	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf(
				"task panic: %v\n%s",
				p,
				debug.Stack(),
			)
		} else if !returned {
			err = fmt.Errorf(
				"task exited without returning",
			)
		}

		done <- completion{
			id:       task.ID,
			duration: time.Since(start),
			err:      err,
			release:  release,
		}
	}()

	if err = ctx.Err(); err == nil {
		err = task.Run(ctx)
	}

	returned = true
}
