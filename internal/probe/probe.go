package probe

import (
	"context"

	"github.com/chi2l3s/vectra/media"
)

type Prober interface {
	Probe(
		ctx context.Context,
		path string,
	) (media.Metadata, error)
}
