package thumbnails

import (
	"context"
	"time"

	"github.com/chi2l3s/vectra/plan"
)

const IndexName = "thumbnails.vtt"

type Options struct {
	Interval    time.Duration
	LongEdge    int
	Columns     int
	Rows        int
	JPEGQuality int
}

func DefaultOptions() Options {
	return Options{
		Interval:    5 * time.Second,
		LongEdge:    160,
		Columns:     5,
		Rows:        5,
		JPEGQuality: 85,
	}
}

type Request struct {
	Source    string
	Directory string
	Plan      plan.Plan
	Options   Options
}

type Result struct {
	Directory  string
	Index      string
	Width      int
	Height     int
	FrameCount int
	AtlasCount int
}

type Generator interface {
	Generate(context.Context, Request) (Result, error)
}
