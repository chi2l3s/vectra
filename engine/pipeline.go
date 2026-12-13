package engine

import (
	"context"

	"github.com/chi2l3s/vectra/internal/artifacts"
	"github.com/chi2l3s/vectra/internal/packaging"
	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/internal/transcode"
	"github.com/chi2l3s/vectra/plan"
)

func (e *Engine) buildGraph(
	source string,
	w *artifacts.Workspace,
	p plan.Plan,
	opt thumbnails.Options,
	emit func(Event),
) (*pipeline.Graph, error) {
	g, encoded, err := transcode.BuildGraph(
		e.encoder,
		source,
		w.Encoded(),
		p,

		transcode.Options{
			GroupSize: e.options.GroupSize,

			VideoBudget: resources.Budget{
				CPUThreads: e.options.VideoThreads,
				MemoryMiB:  2048,
				IOSlots:    1,
			},

			AudioBudget: resources.Budget{
				CPUThreads: 1,
				MemoryMiB:  256,
				IOSlots:    1,
			},

			OnProgress: func(
				id string,
				p transcode.Progress,
			) {
				emit(Event{
					Kind:    EventProgress,
					TaskID:  id,
					Encoded: p.Encoded,
					Frame:   p.Frame,
					Speed:   p.Speed,
				})
			},
		},
	)

	if err != nil {
		return nil, err
	}

	g, err = packaging.AppendTask(
		g,
		e.packager,

		packaging.Request{
			Artifacts:       encoded,
			Directory:       w.Media(),
			SegmentDuration: p.SegmentDuration,
		},

		resources.Budget{
			CPUThreads: 2,
			MemoryMiB:  512,
			IOSlots:    2,
		},
	)

	if err != nil {
		return nil, err
	}

	g, err = thumbnails.AppendTask(
		g,
		e.sprites,

		thumbnails.Request{
			Source:    source,
			Directory: w.Thumbnails(),
			Plan:      p,
			Options:   opt,
		},

		resources.Budget{
			CPUThreads: 2,
			MemoryMiB:  512,
			IOSlots:    1,
		},
	)

	if err != nil {
		return nil, err
	}

	tasks := g.Tasks()

	for i := range tasks {
		id, run := tasks[i].ID, tasks[i].Run

		tasks[i].Run = func(
			ctx context.Context,
		) error {
			emit(Event{
				Kind:   EventTaskStart,
				TaskID: id,
			})

			err := run(ctx)

			emit(Event{
				Kind:   EventTaskEnd,
				TaskID: id,
				Err:    err,
			})

			return err
		}
	}

	return pipeline.NewGraph(tasks...)
}
