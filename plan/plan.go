package plan

import "time"

type Plan struct {
	Duration        time.Duration
	SegmentDuration time.Duration
	Video           VideoPlan
	Audio           []AudioRendition
}
