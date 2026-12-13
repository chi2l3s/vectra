package packaging

import (
	"context"
	"time"

	"github.com/chi2l3s/vectra/internal/transcode"
)

const ManifestName = "manifest.mpd"

type Request struct {
	Artifacts       transcode.Artifacts
	Directory       string
	SegmentDuration time.Duration
}

type Result struct {
	Directory string
	Manifest  string
}

type Packager interface {
	Package(context.Context, Request) (Result, error)
}
