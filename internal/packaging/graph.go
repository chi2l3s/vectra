package packaging

import (
	"context"
	"fmt"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/transcode"
)

func AppendTask(
	g *pipeline.Graph,
	p Packager,
	r Request,
	budget resources.Budget,
) (*pipeline.Graph, error) {
	if g == nil || p == nil {
		return nil, fmt.Errorf(
			"graph and packager are required",
		)
	}

	tasks := g.Tasks()

	if len(tasks) == 0 {
		return nil, fmt.Errorf(
			"empty transcode graph",
		)
	}

	deps := make(
		[]string,
		0,
		len(tasks),
	)

	for _, t := range tasks {
		deps = append(deps, t.ID)
	}

	r.Artifacts.Video = append(
		[]transcode.VideoOutput(nil),
		r.Artifacts.Video...,
	)

	r.Artifacts.Audio = append(
		[]transcode.AudioOutput(nil),
		r.Artifacts.Audio...,
	)

	tasks = append(tasks, pipeline.Task{
		ID:        "dash-package",
		DependsOn: deps,
		Resources: budget,

		Run: func(ctx context.Context) error {
			_, err := p.Package(ctx, r)

			return err
		},
	})

	return pipeline.NewGraph(tasks...)
}
