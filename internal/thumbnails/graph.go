package thumbnails

import (
	"context"
	"fmt"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/plan"
)

func AppendTask(
	g *pipeline.Graph,
	generator Generator,
	r Request,
	budget resources.Budget,
) (*pipeline.Graph, error) {
	if g == nil || generator == nil {
		return nil, fmt.Errorf(
			"graph and thumbnail generator are required",
		)
	}

	if _, err := buildLayout(r); err != nil {
		return nil, err
	}

	r.Plan.Video.Renditions = append(
		[]plan.VideoRendition(nil),
		r.Plan.Video.Renditions...,
	)

	tasks := g.Tasks()

	tasks = append(tasks, pipeline.Task{
		ID:        "sprites",
		Resources: budget,

		Run: func(ctx context.Context) error {
			_, err := generator.Generate(
				ctx,
				r,
			)

			return err
		},
	})

	return pipeline.NewGraph(tasks...)
}
