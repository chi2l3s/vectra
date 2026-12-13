package scheduler

import (
	"context"
	"errors"
	"fmt"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
)

type Scheduler struct {
	pool *resources.Pool
}

func New(pool *resources.Pool) (*Scheduler, error) {
	if pool == nil {
		return nil, fmt.Errorf(
			"resource pool is required",
		)
	}

	return &Scheduler{pool: pool}, nil
}

func (s *Scheduler) Run(
	ctx context.Context,
	graph *pipeline.Graph,
) (Result, error) {
	if graph == nil {
		return Result{}, fmt.Errorf(
			"pipeline is required",
		)
	}

	tasks := graph.Tasks()

	if len(tasks) == 0 {
		return Result{}, fmt.Errorf("empty pipeline")
	}

	byID := make(
		map[string]pipeline.Task, len(tasks),
	)

	incoming := make(
		map[string]int, len(tasks),
	)

	children := make(
		map[string][]string, len(tasks),
	)

	result := Result{
		Tasks: make(
			map[string]TaskResult,
			len(tasks),
		),
	}

	ready := make([]string, 0, len(tasks))

	for _, t := range tasks {
		if err := s.pool.Check(t.Resources); err != nil {
			return Result{}, &TaskError{
				ID:    t.ID,
				Cause: err,
			}
		}

		byID[t.ID] = t
		incoming[t.ID] = len(t.DependsOn)

		result.Tasks[t.ID] = TaskResult{
			Status: Pending,
		}

		if len(t.DependsOn) == 0 {
			ready = append(ready, t.ID)
		}

		for _, dep := range t.DependsOn {
			children[dep] = append(
				children[dep],
				t.ID,
			)
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan completion)

	running, finished := 0, 0

	var firstErr error

	stop := func(err error) {
		if firstErr == nil {
			firstErr = err
			cancel()
		}
	}

	for finished < len(tasks) {
		if err := ctx.Err(); err != nil {
			stop(err)
		}

		changed := s.pool.Changed()

		if firstErr == nil {
			blocked := ready[:0]

			for _, id := range ready {
				if err := ctx.Err(); err != nil {
					stop(err)
					break
				}

				task := byID[id]

				release, ok, err :=
					s.pool.TryAcquire(task.Resources)

				if err != nil {
					stop(&TaskError{
						ID:    id,
						Cause: err,
					})
					break
				}

				if !ok {
					blocked = append(blocked, id)
					continue
				}

				running++

				result.Tasks[id] = TaskResult{
					Status: Running,
				}

				go execute(
					runCtx,
					task,
					release,
					done,
				)
			}

			ready = blocked
		}

		if firstErr != nil && running == 0 {
			break
		}

		cancelSignal := ctx.Done()

		if firstErr != nil {
			cancelSignal = nil
			changed = nil
		}

		if len(ready) == 0 {
			changed = nil
		}

		select {
		case <-cancelSignal:
			stop(ctx.Err())

		case <-changed:
			// Resources changed. Retry ready tasks.

		case c := <-done:
			c.release()

			running--
			finished++

			status := Succeeded

			if c.err != nil {
				status = Failed

				if errors.Is(
					c.err,
					context.Canceled,
				) || errors.Is(
					c.err,
					context.DeadlineExceeded,
				) {
					status = Canceled
				}

				if err := ctx.Err(); err != nil {
					stop(err)
				} else {
					stop(&TaskError{
						ID:    c.id,
						Cause: c.err,
					})
				}
			}

			result.Tasks[c.id] = TaskResult{
				Status:   status,
				Duration: c.duration,
				Err:      c.err,
			}

			if c.err == nil && firstErr == nil {
				for _, id := range children[c.id] {
					incoming[id]--

					if incoming[id] == 0 {
						ready = append(ready, id)
					}
				}
			}
		}
	}

	for id, r := range result.Tasks {
		if r.Status == Pending {
			r.Status = Skipped
			result.Tasks[id] = r
		}
	}

	return result, firstErr
}
