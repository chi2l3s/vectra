package planner

import (
	"fmt"
	"sort"

	"github.com/chi2l3s/vectra/media"
	"github.com/chi2l3s/vectra/plan"
)

func buildLadder(
	g geometry,
	targets []media.VideoTarget,
) ([]plan.VideoRendition, error) {
	sorted := append(
		[]media.VideoTarget(nil),
		targets...,
	)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ShortEdge < sorted[j].ShortEdge
	})

	result := make(
		[]plan.VideoRendition,
		0,
		len(sorted),
	)

	seen := make(map[[2]int]bool)

	add := func(t media.VideoTarget) {
		w, h := g.fit(t.ShortEdge)

		size := [2]int{w, h}

		if w < 2 || h < 2 || seen[size] {
			return
		}

		seen[size] = true

		result = append(result, plan.VideoRendition{
			ID: fmt.Sprintf(
				"h264-%dx%d",
				w,
				h,
			),
			Codec:       "h264",
			Width:       w,
			Height:      h,
			BitrateKbps: t.BitrateKbps,
		})
	}

	for _, t := range sorted {
		if float64(t.ShortEdge) < g.shortEdge()+1e-8 {
			add(t)
		}
	}

	if len(result) == 0 && float64(sorted[0].ShortEdge) > g.shortEdge() {
		add(sorted[0])
	}

	if len(result) == 0 {
		return nil, fmt.Errorf(
			"no usable video renditions",
		)
	}

	return result, nil
}
