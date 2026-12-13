package planner

import (
	"github.com/chi2l3s/vectra/media"
	"github.com/chi2l3s/vectra/plan"
)

func buildAudio(m media.Metadata) []plan.AudioRendition {
	var result []plan.AudioRendition

	for _, s := range m.Streams {
		if s.Kind != media.StreamAudio || s.Audio == nil {
			continue
		}

		channels, bitrate := 2, 128

		if s.Audio.Channels == 1 {
			channels, bitrate = 1, 96
		}

		result = append(result, plan.AudioRendition{
			SourceIndex: s.Index,
			SampleRate:  48000,
			Channels:    channels,
			BitrateKbps: bitrate,
			Language:    s.Language,
			Title:       s.Title,
			Default:     s.Default,
		})
	}

	return result
}
