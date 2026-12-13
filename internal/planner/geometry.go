package planner

import (
	"fmt"
	"math"

	"github.com/chi2l3s/vectra/media"
)

type geometry struct {
	width  float64
	height float64
}

func sourceGeometry(v media.VideoInfo) (geometry, error) {
	if v.Width < 2 || v.Height < 2 ||
		v.Width > 32768 || v.Height > 32768 {
		return geometry{}, fmt.Errorf(
			"unsupported source dimensions: %dx%d",
			v.Width,
			v.Height,
		)
	}

	if math.IsNaN(v.Rotation) ||
		math.IsInf(v.Rotation, 0) {
		return geometry{}, fmt.Errorf("invalid rotation")
	}

	angle := math.Mod(v.Rotation, 360)
	turns := math.Round(angle / 90)

	if math.Abs(angle-turns*90) > 0.01 {
		return geometry{}, fmt.Errorf(
			"unsupported rotation: %g",
			v.Rotation,
		)
	}

	sar := 1.0

	if v.SampleAspectRatio.Valid() {
		sar = v.SampleAspectRatio.Float64()
	}

	w := float64(v.Width)
	h := float64(v.Height)

	dw := w * sar
	dh := h

	if int(turns)%2 != 0 {
		w, h = h, w
		dw, dh = dh, dw
	}

	scale := math.Min(
		1,
		math.Min(w/dw, h/dh),
	)

	g := geometry{
		width:  dw * scale,
		height: dh * scale,
	}

	if g.shortEdge() < 2-1e-8 {
		return geometry{}, fmt.Errorf(
			"sqaure-pixel dimensions too small",
		)
	}

	return g, nil
}

func (g geometry) shortEdge() float64 {
	return math.Min(g.width, g.height)
}

func (g geometry) fit(edge int) (int, int) {
	scale := math.Min(
		1,
		float64(edge)/g.shortEdge(),
	)

	return evenFloor(g.width * scale), evenFloor(g.height * scale)
}

func evenFloor(v float64) int {
	return int(math.Floor(v/2+1e-9)) * 2
}
