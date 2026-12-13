package thumbnails

import (
	"fmt"
	"math"
	"time"
)

type layout struct {
	width, height int
	columns, rows int
	quality       int
	intervalMS    int64
	durationMS    int64
	count         int
}

func buildLayout(r Request) (layout, error) {
	o := r.Options

	if o.Interval < 100*time.Millisecond ||
		o.Interval > time.Hour ||
		o.Interval%time.Millisecond != 0 ||
		o.LongEdge < 2 ||
		o.LongEdge > 512 ||
		o.Columns < 1 ||
		o.Columns > 16 ||
		o.Rows < 1 ||
		o.Rows > 16 ||
		o.JPEGQuality < 1 ||
		o.JPEGQuality > 100 {

		return layout{}, fmt.Errorf(
			"invalid thumbnail options",
		)
	}

	if r.Plan.Duration <= 0 ||
		r.Plan.Video.SourceIndex < 0 {
		return layout{}, fmt.Errorf(
			"invalid video duration or stream index",
		)
	}

	var w, h int

	for _, v := range r.Plan.Video.Renditions {
		if v.Width < 2 ||
			v.Height < 2 ||
			v.Width > 32768 ||
			v.Height > 32768 {
			return layout{}, fmt.Errorf(
				"invalid rendition dimensions",
			)
		}

		if v.Width*v.Height > w*h {
			w, h = v.Width, v.Height
		}
	}

	if w == 0 {
		return layout{}, fmt.Errorf(
			"no video renditions",
		)
	}

	scale := math.Min(
		1,
		float64(o.LongEdge)/float64(max(w, h)),
	)

	w = max(1, int(math.Round(float64(w)*scale)))
	h = max(1, int(math.Round(float64(h)*scale)))

	if w*o.Columns > 4096 ||
		h*o.Rows > 4096 {
		return layout{}, fmt.Errorf(
			"atlas exceeds 4096 pixels per axis",
		)
	}

	duration := int64(
		r.Plan.Duration / time.Millisecond,
	)

	if r.Plan.Duration%time.Millisecond != 0 {
		duration++
	}

	interval := int64(
		o.Interval / time.Millisecond,
	)

	count := 1 + (duration-1)/interval

	if count > 100000 {
		return layout{}, fmt.Errorf(
			"too many thumbnails",
		)
	}

	return layout{
		width:      w,
		height:     h,
		columns:    o.Columns,
		rows:       o.Rows,
		quality:    o.JPEGQuality,
		intervalMS: interval,
		durationMS: duration,
		count:      int(count),
	}, nil
}

func (l layout) capacity() int {
	return l.columns * l.rows
}
