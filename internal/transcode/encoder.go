package transcode

import (
	"context"
	"time"

	"github.com/chi2l3s/vectra/plan"
)

type VideoOutput struct {
	Rendition plan.VideoRendition
	Path      string
}

type AudioOutput struct {
	Rendition plan.AudioRendition
	Path      string
}

type VideoRequest struct {
	Source          string
	SourceIndex     int
	Timing          plan.VideoTiming
	SegmentDuration time.Duration
	Outputs         []VideoOutput
	EncoderThreads  int
	OnProgress      func(Progress)
}

type AudioRequest struct {
	Source     string
	Outputs    []AudioOutput
	OnProgress func(Progress)
}

type Encoder interface {
	EncodeVideo(context.Context, VideoRequest) error
	EncodeAudio(context.Context, AudioRequest) error
}
