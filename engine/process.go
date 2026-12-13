package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chi2l3s/vectra/internal/artifacts"
	"github.com/chi2l3s/vectra/internal/planner"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/media"
)

func (e *Engine) Process(
	ctx context.Context,
	r Request,
) (result Result, err error) {
	if e == nil || e.jobs == nil {
		return Result{}, fmt.Errorf(
			"engine is not initialized",
		)
	}

	if err := r.Validate(); err != nil {
		return Result{}, err
	}

	emit := eventEmitter(r.OnEvent)

	defer func() {
		if err != nil {
			emit(Event{
				Kind: EventFailed,
				Err:  err,
			})
		} else if result.Directory != "" {
			emit(Event{Kind: EventDone})
		}
	}()

	emit(Event{
		Kind:  EventPhase,
		Phase: "waiting",
	})

	select {
	case e.jobs <- struct{}{}:
		defer func() {
			<-e.jobs
		}()

	case <-ctx.Done():
		return Result{}, ctx.Err()
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	source, err := filepath.Abs(r.Source)

	if err != nil {
		return Result{}, err
	}

	info, err := os.Stat(source)

	if err != nil {
		return Result{}, err
	}

	if !info.Mode().IsRegular() {
		return Result{}, fmt.Errorf(
			"source must be a regular file",
		)
	}

	w, err := artifacts.NewWorkspace(
		r.Destination,
	)

	if err != nil {
		return Result{}, err
	}

	defer func() {
		if closeErr := w.Close(); closeErr != nil {
			if err != nil {
				err = errors.Join(err, closeErr)
			} else {
				result.CleanupWarning = closeErr.Error()
			}
		}
	}()

	emit(Event{
		Kind:  EventPhase,
		Phase: "probe",
	})

	var metadata media.Metadata

	err = e.withResources(
		ctx,

		resources.Budget{
			CPUThreads: 1,
			MemoryMiB:  128,
			IOSlots:    1,
		},

		func() error {
			var probeErr error

			metadata, probeErr = e.prober.Probe(
				ctx,
				source,
			)

			return probeErr
		},
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"probe: %w", err,
		)
	}

	emit(Event{
		Kind:  EventPhase,
		Phase: "plan",
	})

	p, err := planner.Build(
		metadata,
		r.Profile,
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"plan: %w", err,
		)
	}

	opt := r.Thumbnails

	if opt == (ThumbnailOptions{}) {
		opt = DefaultThumbnailOptions()
	}

	spriteOptions := thumbnails.Options(opt)

	g, err := e.buildGraph(
		source,
		w,
		p,
		spriteOptions,
		emit,
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"build pipeline: %w", err,
		)
	}

	emit(Event{
		Kind:  EventPhase,
		Phase: "pipeline",
	})

	if _, err := e.scheduler.Run(ctx, g); err != nil {
		return Result{}, fmt.Errorf(
			"pipeline: %w", err,
		)
	}

	emit(Event{
		Kind:  EventPhase,
		Phase: "finalize",
	})

	var published artifacts.Result

	err = e.withResources(
		ctx,

		resources.Budget{
			CPUThreads: 1,
			MemoryMiB:  512,
			IOSlots:    1,
		},

		func() error {
			var finalErr error

			published, finalErr = artifacts.Finalize(
				ctx,
				w,
				p,
				spriteOptions,
			)

			return finalErr
		},
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"finalize: %w", err,
		)
	}

	return Result{
		Directory:      published.Directory,
		Manifest:       published.Manifest,
		Metadata:       published.Metadata,
		ThumbnailIndex: published.ThumbnailIndex,
	}, nil
}

func (e *Engine) withResources(
	ctx context.Context,
	b resources.Budget,
	fn func() error,
) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		changed := e.pool.Changed()

		release, ok, err := e.pool.TryAcquire(b)

		if err != nil {
			return err
		}

		if ok {
			defer release()

			if err := ctx.Err(); err != nil {
				return err
			}

			return fn()
		}

		select {
		case <-changed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
