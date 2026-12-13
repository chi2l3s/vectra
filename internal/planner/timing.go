package planner

import (
	"fmt"
	"math/big"
	"time"

	"github.com/chi2l3s/vectra/media"
	"github.com/chi2l3s/vectra/plan"
)

func buildTiming(
	v media.VideoInfo,
	segment time.Duration,
) (plan.VideoTiming, error) {
	fps := v.AverageFrameRate

	if !fps.Valid() {
		fps = v.NominalFrameRate
	}

	if !fps.Valid() {
		return plan.VideoTiming{}, fmt.Errorf(
			"unknown source frame rate",
		)
	}

	frames := big.NewRat(fps.Num, fps.Den)

	frames.Mul(
		frames,
		big.NewRat(
			int64(segment),
			int64(time.Second),
		),
	)

	if frames.Cmp(big.NewRat(1, 1)) < 0 {
		return plan.VideoTiming{}, fmt.Errorf(
			"segment duration is shorter than one frame",
		)
	}

	count := new(big.Int)
	rem := new(big.Int)

	count.QuoRem(
		frames.Num(),
		frames.Denom(),
		rem,
	)

	if rem.Sign() != 0 {
		count.Add(count, big.NewInt(1))
	}

	if !count.IsInt64() ||
		count.Int64() > 2147483647 {
		return plan.VideoTiming{}, fmt.Errorf(
			"GOP size exceeds supported range",
		)
	}

	return plan.VideoTiming{
		FrameRate:    fps,
		MaxGOPFrames: int(count.Int64()),
	}, nil
}
