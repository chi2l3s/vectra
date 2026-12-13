package planner

import (
	"fmt"

	"github.com/chi2l3s/vectra/media"
	"github.com/chi2l3s/vectra/plan"
)

func Build(
	metadata media.Metadata,
	profile media.Profile,
) (plan.Plan, error) {
	if err := profile.Validate(); err != nil {
		return plan.Plan{}, fmt.Errorf(
			"invalid profile: %w",
			err,
		)
	}

	source, ok := metadata.PrimaryVideo()

	if !ok {
		return plan.Plan{}, fmt.Errorf(
			"no primary video stream",
		)
	}

	switch source.Video.ColorTransfer {
	case "smpte2084", "arib-std-b67":
		return plan.Plan{}, fmt.Errorf(
			"HDR transcoding is not supported yet",
		)
	}

	switch source.Video.FieldOrder {
	case "tt", "bb", "tb", "bt":
		return plan.Plan{}, fmt.Errorf(
			"interlaced video is not supported yet",
		)
	}

	g, err := sourceGeometry(*source.Video)

	if err != nil {
		return plan.Plan{}, err
	}

	timing, err := buildTiming(
		*source.Video,
		profile.SegmentDuration,
	)

	if err != nil {
		return plan.Plan{}, err
	}

	renditions, err := buildLadder(
		g,
		profile.Video,
	)

	if err != nil {
		return plan.Plan{}, err
	}

	duration := metadata.Duration

	if duration <= 0 {
		duration = source.Duration
	}

	return plan.Plan{
		Duration:        duration,
		SegmentDuration: profile.SegmentDuration,

		Video: plan.VideoPlan{
			SourceIndex: source.Index,
			Timing:      timing,
			Renditions:  renditions,
		},

		Audio: buildAudio(metadata),
	}, nil
}
