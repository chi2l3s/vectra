package plan

import "github.com/chi2l3s/vectra/media"

type VideoPlan struct {
	SourceIndex int
	Timing      VideoTiming
	Renditions  []VideoRendition
}

type VideoTiming struct {
	FrameRate    media.Rational
	MaxGOPFrames int
}

type VideoRendition struct {
	ID          string
	Codec       string
	Width       int
	Height      int
	BitrateKbps int
}
