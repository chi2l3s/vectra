package engine

import (
	"github.com/chi2l3s/vectra/internal/packaging"
	"github.com/chi2l3s/vectra/internal/probe"
	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/scheduler"
	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/internal/transcode"
)

type Engine struct {
	options   Options
	pool      *resources.Pool
	scheduler *scheduler.Scheduler
	jobs      chan struct{}

	prober   probe.Prober
	encoder  transcode.Encoder
	packager packaging.Packager
	sprites  thumbnails.Generator
}

func New(options Options) (*Engine, error) {
	o, err := normalizeOptions(options)

	if err != nil {
		return nil, err
	}

	specs := toolSpecs(o)
	paths := make([]string, len(specs))

	for i, t := range specs {
		paths[i], err = resolveTool(t)

		if err != nil {
			return nil, err
		}
	}

	e, err := newEngine(o)

	if err != nil {
		return nil, err
	}

	runner := process.ExecRunner{}

	e.prober = probe.NewFFprobe(
		runner, paths[1],
	)

	e.encoder = transcode.NewFFmpeg(
		runner, paths[0],
	)

	e.packager = packaging.NewShaka(
		runner, paths[2],
	)

	e.sprites = thumbnails.NewFFmpeg(
		runner, paths[0],
	)

	return e, nil
}

func newEngine(o Options) (*Engine, error) {
	pool, err := resources.NewPool(
		resources.Budget{
			CPUThreads: o.CPUThreads,
			MemoryMiB:  o.MemoryMiB,
			IOSlots:    o.IOSlots,
		},
		o.MaxParallel,
	)

	if err != nil {
		return nil, err
	}

	sched, err := scheduler.New(pool)

	if err != nil {
		return nil, err
	}

	return &Engine{
		options:   o,
		pool:      pool,
		scheduler: sched,

		jobs: make(
			chan struct{},
			o.MaxJobs,
		),
	}, nil
}
