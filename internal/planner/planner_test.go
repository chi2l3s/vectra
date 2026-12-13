package planner

import (
	"reflect"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/media"
)

func source(
	w, h int,
	rotation float64,
	sar media.Rational,
) media.Metadata {
	return media.Metadata{
		Duration: 10 * time.Second,

		Streams: []media.Stream{
			{
				Index: 2,
				Kind:  media.StreamVideo,

				Video: &media.VideoInfo{
					Width:             w,
					Height:            h,
					Rotation:          rotation,
					SampleAspectRatio: sar,

					AverageFrameRate: media.Rational{
						Num: 30000,
						Den: 1001,
					},
				},
			},
		},
	}
}

func TestLadder(t *testing.T) {
	tests := []struct {
		name     string
		w, h     int
		rotation float64
		sar      media.Rational
		count    int
		lastW    int
		lastH    int
	}{
		{
			"1080p", 1920, 1080, 0,
			media.Rational{},
			6, 1920, 1080,
		},
		{
			"portrait", 1080, 1920, 0,
			media.Rational{},
			6, 1080, 1920,
		},
		{
			"rotated", 1920, 1080, -90,
			media.Rational{},
			6, 1080, 1920,
		},
		{
			"anamorphic", 720, 576, 0,
			media.Rational{Num: 16, Den: 15},
			4, 640, 480,
		},
		{
			"small", 120, 80, 0,
			media.Rational{},
			1, 120, 80,
		},
		{
			"odd", 641, 361, 0,
			media.Rational{},
			3, 638, 360,
		},
		{
			"8k", 7680, 4320, 0,
			media.Rational{},
			9, 7680, 4320,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Build(
				source(
					tt.w,
					tt.h,
					tt.rotation,
					tt.sar,
				),
				media.StandardProfile(),
			)

			if err != nil {
				t.Fatal(err)
			}

			r := p.Video.Renditions

			if len(r) != tt.count {
				t.Fatalf(
					"got %d renditions, want %d",
					len(r),
					tt.count,
				)
			}

			last := r[len(r)-1]

			if last.Width != tt.lastW ||
				last.Height != tt.lastH {
				t.Fatalf("last=%+v", last)
			}

			for _, v := range r {
				if v.Width%2 != 0 ||
					v.Height%2 != 0 {
					t.Fatalf(
						"odd dimensions: %+v",
						v,
					)
				}
			}

			if p.Video.SourceIndex != 2 ||
				p.Video.Timing.MaxGOPFrames != 120 ||
				p.Video.Timing.FrameRate != (media.Rational{
					Num: 30000,
					Den: 1001,
				}) {
				t.Fatalf(
					"unexpected video plan: %+v",
					p.Video,
				)
			}
		})
	}
}

func TestDeterministic(t *testing.T) {
	m := source(
		1920, 1080, 0,
		media.Rational{},
	)

	profile := media.StandardProfile()

	profile.Video[0], profile.Video[5] =
		profile.Video[5], profile.Video[0]

	before := append(
		[]media.VideoTarget(nil),
		profile.Video...,
	)

	a, err := Build(m, profile)

	if err != nil {
		t.Fatal(err)
	}

	b, err := Build(
		m,
		media.StandardProfile(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(a, b) ||
		!reflect.DeepEqual(before, profile.Video) {
		t.Fatal(
			"non-deterministic output or profile mutation",
		)
	}
}

func TestTiming(t *testing.T) {
	m := source(
		640, 360, 0,
		media.Rational{},
	)

	v := m.Streams[0].Video

	v.AverageFrameRate = media.Rational{}

	v.NominalFrameRate = media.Rational{
		Num: 25,
		Den: 1,
	}

	p, err := Build(
		m,
		media.StandardProfile(),
	)

	if err != nil ||
		p.Video.Timing.MaxGOPFrames != 100 {
		t.Fatalf("plan=%+v err=%v", p, err)
	}

	v.NominalFrameRate = media.Rational{}

	if _, err := Build(
		m,
		media.StandardProfile(),
	); err == nil {
		t.Fatal("expected missing FPS error")
	}
}

func TestInvalidInput(t *testing.T) {
	if _, err := Build(
		media.Metadata{},
		media.StandardProfile(),
	); err == nil {
		t.Fatal("expected missing video error")
	}

	m := source(
		640, 360, 45,
		media.Rational{},
	)

	if _, err := Build(
		m,
		media.StandardProfile(),
	); err == nil {
		t.Fatal("expected rotation error")
	}

	m = source(
		640, 360, 0,
		media.Rational{},
	)

	profile := media.StandardProfile()
	profile.SegmentDuration = time.Millisecond

	if _, err := Build(
		m,
		profile,
	); err == nil {
		t.Fatal("expected segment duration error")
	}
}

func TestDuplicateDimensions(t *testing.T) {
	profile := media.Profile{
		Video: []media.VideoTarget{
			{
				ShortEdge:   145,
				BitrateKbps: 200,
			},
			{
				ShortEdge:   144,
				BitrateKbps: 150,
			},
		},

		SegmentDuration: 4 * time.Second,
	}

	p, err := Build(
		source(
			500, 500, 0,
			media.Rational{},
		),
		profile,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(p.Video.Renditions) != 1 ||
		p.Video.Renditions[0].BitrateKbps != 150 {
		t.Fatalf(
			"unexpected renditions: %+v",
			p.Video.Renditions,
		)
	}
}
