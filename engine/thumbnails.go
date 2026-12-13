package engine

import "time"

type ThumbnailOptions struct {
	Interval    time.Duration
	LongEdge    int
	Columns     int
	Rows        int
	JPEGQuality int
}

func DefaultThumbnailOptions() ThumbnailOptions {
	return ThumbnailOptions{
		Interval:    5 * time.Second,
		LongEdge:    160,
		Columns:     5,
		Rows:        5,
		JPEGQuality: 85,
	}
}
