package probe

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/media"
)

type fakeRunner struct {
	json string
	err  error
}

func (f fakeRunner) Run(
	_ context.Context,
	c process.Command,
) (process.Result, error) {
	if f.err != nil {
		return process.Result{}, f.err
	}

	_, err := io.WriteString(c.Stdout, f.json)

	return process.Result{}, err
}

func TestProbeMetadata(t *testing.T) {
	p := NewFFprobe(fakeRunner{json: `{
		"format": {
			"format_name": "mov,mp4",
			"duration": "12.500000",
			"size": "10000"
		},
		"streams": [
			{
				"index": 0,
				"codec_type": "video",
				"width": 500,
				"height": 500,
				"disposition": {
					"attached_pic": 1,
					"default": 1
				}
			},
			{
				"index": 2,
				"codec_type": "video",
				"codec_name": "h264",
				"width": 1920,
				"height": 1080,
				"avg_frame_rate": "30000/1001",
				"sample_aspect_ratio": "1:1",
				"time_base": "1/90000",
				"side_data_list": [
					{
						"side_data_type": "Display Matrix",
						"rotation": -90
					}
				]
			},
			{
				"index": 4,
				"codec_type": "audio",
				"codec_name": "aac",
				"sample_rate": "48000",
				"channels": 2,
				"tags": {
					"language": "rus"
				}
			}
		]
	}`}, "")

	m, err := p.Probe(
		context.Background(),
		"input.mp4",
	)

	if err != nil {
		t.Fatal(err)
	}

	if m.Duration != 12500*time.Millisecond ||
		m.SizeBytes != 10000 ||
		len(m.Streams) != 3 {
		t.Fatalf("unexpected metadata: %+v", m)
	}

	s, ok := m.PrimaryVideo()

	if !ok || s.Index != 2 || s.Video == nil {
		t.Fatalf("unexpected video: %+v", s)
	}

	v := s.Video

	if v.AverageFrameRate != (media.Rational{
		Num: 30000,
		Den: 1001,
	}) || v.SampleAspectRatio != (media.Rational{
		Num: 1,
		Den: 1,
	}) || v.Rotation != -90 {
		t.Fatalf("unexpected video: %+v", v)
	}

	a := m.Streams[2]

	if a.Audio == nil ||
		a.Audio.SampleRate != 48000 ||
		a.Language != "rus" {
		t.Fatalf("unexpected audio: %+v", a)
	}
}

func TestProbeMissingValues(t *testing.T) {
	p := NewFFprobe(fakeRunner{json: `{
		"format": {
			"duration": "N/A"
		},
		"streams": [
			{
				"index": 0,
				"codec_type": "video",
				"width": 640,
				"height": 360,
				"avg_frame_rate": "0/0"
			}
		]
	}`}, "")

	m, err := p.Probe(
		context.Background(),
		"input.mkv",
	)

	if err != nil {
		t.Fatal(err)
	}

	if m.Duration != 0 ||
		m.StartTime != nil ||
		m.Streams[0].Video.AverageFrameRate.Valid() {
		t.Fatalf("unexpected metadata: %+v", m)
	}
}

func TestProbeErrors(t *testing.T) {
	for _, value := range []string{
		`invalid json`,
		`{"streams":[]}`,
	} {
		p := NewFFprobe(fakeRunner{
			json: value,
		}, "")

		_, err := p.Probe(
			context.Background(),
			"input.mp4",
		)

		if err == nil {
			t.Fatal("expected error")
		}
	}

	p := NewFFprobe(fakeRunner{
		err: context.Canceled,
	}, "")

	_, err := p.Probe(
		context.Background(),
		"input.mp4",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProbeOutputLimit(t *testing.T) {
	p := NewFFprobe(fakeRunner{
		json: strings.Repeat("x", maxProbeOutput+1),
	}, "")

	_, err := p.Probe(
		context.Background(),
		"input.mp4",
	)

	if !errors.Is(err, errOutputLimit) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProbeRealFile(t *testing.T) {
	path := os.Getenv("VECTRA_TEST_VIDEO")

	if path == "" {
		t.Skip("VECTRA_TEST_VIDEO not set")
	}

	p := NewFFprobe(
		process.ExecRunner{},
		"",
	)

	m, err := p.Probe(
		context.Background(),
		path,
	)

	if err != nil {
		t.Fatal(err)
	}

	s, ok := m.PrimaryVideo()

	if !ok {
		t.Fatal("no primary video")
	}

	t.Logf(
		"format=%s duration=%s codec=%s resolution=%dx%d fps=%.3f",
		m.Format,
		m.Duration,
		s.Codec,
		s.Video.Width,
		s.Video.Height,
		s.Video.AverageFrameRate.Float64(),
	)
}
