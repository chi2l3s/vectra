package engine

import (
	"fmt"
	"strings"

	"github.com/chi2l3s/vectra/media"
)

type Request struct {
	Source      string
	Destination string
	Profile     media.Profile

	Thumbnails ThumbnailOptions
	OnEvent    func(Event)
}

func (r Request) Validate() error {
	if strings.TrimSpace(r.Source) == "" {
		return fmt.Errorf("source is required")
	}

	if strings.TrimSpace(r.Destination) == "" {
		return fmt.Errorf("destination is required")
	}

	if err := r.Profile.Validate(); err != nil {
		return fmt.Errorf("invalid profile: %w", err)
	}

	return nil
}
