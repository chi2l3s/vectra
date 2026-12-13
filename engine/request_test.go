package engine_test

import (
	"testing"

	"github.com/chi2l3s/vectra/engine"
	"github.com/chi2l3s/vectra/media"
)

func TestRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*engine.Request)
		wantErr bool
	}{
		{"valid", func(r *engine.Request) {}, false},

		{"empty source", func(r *engine.Request) {
			r.Source = ""
		}, true},

		{"empty destination", func(r *engine.Request) {
			r.Destination = ""
		}, true},

		{"zero duration", func(r *engine.Request) {
			r.Profile.SegmentDuration = 0
		}, true},

		{"empty video", func(r *engine.Request) {
			r.Profile.Video = nil
		}, true},

		{"bad bitrate", func(r *engine.Request) {
			r.Profile.Video[0].BitrateKbps = 0
		}, true},

		{"duplicate", func(r *engine.Request) {
			r.Profile.Video = append(
				r.Profile.Video,
				r.Profile.Video[0],
			)
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := engine.Request{
				Source:      "input.mp4",
				Destination: "output",
				Profile:     media.StandardProfile(),
			}

			tt.change(&r)

			if err := r.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf(
					"Validate() = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestStandardProfileIsIndependent(t *testing.T) {
	a := media.StandardProfile()
	b := media.StandardProfile()

	a.Video[0].BitrateKbps = 1

	if b.Video[0].BitrateKbps == 1 {
		t.Fatal("profiles share mutable state")
	}
}
