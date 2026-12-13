package media

import (
	"fmt"
	"time"
)

type VideoTarget struct {
	ShortEdge   int
	BitrateKbps int
}

type Profile struct {
	Video           []VideoTarget
	SegmentDuration time.Duration
}

func StandardProfile() Profile {
	return Profile{
		Video: []VideoTarget{
			{ShortEdge: 144, BitrateKbps: 150},
			{ShortEdge: 240, BitrateKbps: 350},
			{ShortEdge: 360, BitrateKbps: 650},
			{ShortEdge: 480, BitrateKbps: 1200},
			{ShortEdge: 720, BitrateKbps: 2500},
			{ShortEdge: 1080, BitrateKbps: 5000},
			{ShortEdge: 1440, BitrateKbps: 8000},
			{ShortEdge: 2160, BitrateKbps: 16000},
			{ShortEdge: 4320, BitrateKbps: 45000},
		},
		SegmentDuration: 4 * time.Second,
	}
}

func (p Profile) Validate() error {
	if p.SegmentDuration <= 0 {
		return fmt.Errorf("segment duration must be positive")
	}

	if len(p.Video) == 0 {
		return fmt.Errorf("at least one video target is required")
	}

	seen := make(map[int]struct{}, len(p.Video))

	for _, target := range p.Video {
		if target.ShortEdge <= 0 || target.BitrateKbps <= 0 {
			return fmt.Errorf("invalid video target: %+v", target)
		}

		if _, exists := seen[target.ShortEdge]; exists {
			return fmt.Errorf("duplicate video target: %d", target.ShortEdge)
		}

		seen[target.ShortEdge] = struct{}{}
	}

	return nil
}
