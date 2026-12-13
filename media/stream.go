package media

import "time"

type StreamKind string

const (
	StreamVideo      StreamKind = "video"
	StreamAudio      StreamKind = "audio"
	StreamSubtitle   StreamKind = "subtitle"
	StreamData       StreamKind = "data"
	StreamAttachment StreamKind = "attachment"
	StreamUnknown    StreamKind = "unknown"
)

type Stream struct {
	Index           int
	Kind            StreamKind
	Codec           string
	Profile         string
	BitrateBps      int64
	Duration        time.Duration
	StartTime       *time.Duration
	TimeBase        Rational
	Language        string
	Title           string
	Default         bool
	Forced          bool
	AttachedPicture bool

	Video *VideoInfo
	Audio *AudioInfo
}

type VideoInfo struct {
	Width             int
	Height            int
	AverageFrameRate  Rational
	NominalFrameRate  Rational
	SampleAspectRatio Rational
	Rotation          float64
	PixelFormat       string
	ColorRange        string
	ColorSpace        string
	ColorTransfer     string
	ColorPrimaries    string
	FieldOrder        string
}

type AudioInfo struct {
	SampleRate    int
	Channels      int
	ChannelLayout string
	SampleFormat  string
}
