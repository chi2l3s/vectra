package probe

import (
	"strconv"
	"strings"
	"time"

	"github.com/chi2l3s/vectra/media"
)

func parseRational(value string) media.Rational {
	value = strings.ReplaceAll(value, ":", "/")

	a, b, ok := strings.Cut(value, "/")
	if !ok {
		return media.Rational{}
	}

	num, e1 := strconv.ParseInt(a, 10, 64)
	den, e2 := strconv.ParseInt(b, 10, 64)

	if e1 != nil || e2 != nil ||
		num <= 0 || den <= 0 {
		return media.Rational{}
	}

	return media.Rational{
		Num: num,
		Den: den,
	}
}

func parseTime(value string) *time.Duration {
	d, err := time.ParseDuration(value + "s")

	if err != nil {
		return nil
	}

	return &d
}

func parseDuration(value string) time.Duration {
	d := parseTime(value)

	if d == nil || *d < 0 {
		return 0
	}

	return *d
}

func parsePositive(value string) int64 {
	n, err := strconv.ParseInt(value, 10, 64)

	if err != nil || n <= 0 {
		return 0
	}

	return n
}

func normalize(doc probeDocument) media.Metadata {
	m := media.Metadata{
		Format:     doc.Format.Name,
		Duration:   parseDuration(doc.Format.Duration),
		StartTime:  parseTime(doc.Format.StartTime),
		SizeBytes:  parsePositive(doc.Format.Size),
		BitrateBps: parsePositive(doc.Format.Bitrate),
		Streams:    make([]media.Stream, 0, len(doc.Streams)),
	}

	for _, r := range doc.Streams {
		m.Streams = append(m.Streams, normalizeStream(r))
	}

	return m
}

func normalizeStream(r rawStream) media.Stream {
	s := media.Stream{
		Index:           r.Index,
		Codec:           r.Codec,
		Profile:         r.Profile,
		BitrateBps:      parsePositive(r.Bitrate),
		Duration:        parseDuration(r.Duration),
		StartTime:       parseTime(r.StartTime),
		TimeBase:        parseRational(r.TimeBase),
		Language:        r.Tags.Language,
		Title:           r.Tags.Title,
		Default:         r.Disposition.Default != 0,
		Forced:          r.Disposition.Forced != 0,
		AttachedPicture: r.Disposition.AttachedPic != 0,
	}

	switch media.StreamKind(r.Type) {
	case media.StreamVideo:
		s.Kind = media.StreamVideo

		v := &media.VideoInfo{
			Width:             r.Width,
			Height:            r.Height,
			AverageFrameRate:  parseRational(r.AverageFPS),
			NominalFrameRate:  parseRational(r.NominalFPS),
			SampleAspectRatio: parseRational(r.SAR),
			PixelFormat:       r.PixelFormat,
			ColorRange:        r.ColorRange,
			ColorSpace:        r.ColorSpace,
			ColorTransfer:     r.ColorTransfer,
			ColorPrimaries:    r.ColorPrimaries,
			FieldOrder:        r.FieldOrder,
		}

		for _, side := range r.SideData {
			if side.Type == "Display Matrix" &&
				side.Rotation != nil {
				v.Rotation = *side.Rotation
				break
			}
		}

		s.Video = v

	case media.StreamAudio:
		s.Kind = media.StreamAudio

		rate, err := strconv.Atoi(r.SampleRate)

		if err != nil || rate < 0 {
			rate = 0
		}

		s.Audio = &media.AudioInfo{
			SampleRate:    rate,
			Channels:      r.Channels,
			ChannelLayout: r.ChannelLayout,
			SampleFormat:  r.SampleFormat,
		}

	case media.StreamSubtitle,
		media.StreamData,
		media.StreamAttachment:

		s.Kind = media.StreamKind(r.Type)

	default:
		s.Kind = media.StreamUnknown
	}

	return s
}
