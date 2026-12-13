package validation

import (
	"fmt"
	"math"
)

const maxSegments = 100000
const maxTicks int64 = 1 << 53

type segmentTemplate struct {
	Init        string          `xml:"initialization,attr"`
	Media       string          `xml:"media,attr"`
	Timescale   int64           `xml:"timescale,attr"`
	StartNumber *int64          `xml:"startNumber,attr"`
	PTO         int64           `xml:"presentationTimeOffset,attr"`
	Timeline    []timelineEntry `xml:"SegmentTimeline>S"`
}

type timelineEntry struct {
	T *int64 `xml:"t,attr"`
	D int64  `xml:"d,attr"`
	R int64  `xml:"r,attr"`
}

type span struct {
	start float64
	end   float64
}

func expand(t segmentTemplate) ([]span, error) {
	scale := t.Timescale

	if scale == 0 {
		scale = 1
	}

	if scale < 1 ||
		scale > maxTicks ||
		t.PTO < 0 ||
		t.PTO > maxTicks ||
		(t.StartNumber != nil && *t.StartNumber != 1) ||
		len(t.Timeline) == 0 {
		return nil, fmt.Errorf(
			"unsupported segment template",
		)
	}

	var result []span
	var cursor int64

	for _, s := range t.Timeline {
		if s.T != nil {
			cursor = *s.T
		}

		if s.D <= 0 ||
			s.R < 0 ||
			s.R >= maxSegments ||
			s.R+1 > int64(maxSegments-len(result)) {
			return nil, fmt.Errorf(
				"invalid or excessive timeline repeat",
			)
		}

		for i := int64(0); i <= s.R; i++ {
			if cursor < 0 ||
				cursor > maxTicks ||
				s.D > maxTicks-cursor {
				return nil, fmt.Errorf(
					"invalid segment ticks",
				)
			}

			start := float64(cursor-t.PTO) /
				float64(scale)

			cursor += s.D

			end := float64(cursor-t.PTO) /
				float64(scale)

			if len(result) > 0 &&
				math.Abs(
					start-result[len(result)-1].end,
				) > 0.001 {
				return nil, fmt.Errorf(
					"timeline gap or overlap",
				)
			}

			result = append(
				result,
				span{start, end},
			)
		}
	}

	return result, nil
}

func aligned(a, b []span) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if math.Abs(a[i].start-b[i].start) > 0.001 ||
			math.Abs(a[i].end-b[i].end) > 0.001 {
			return false
		}
	}

	return true
}
