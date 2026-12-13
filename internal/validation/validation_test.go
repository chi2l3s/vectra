package validation

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTimeline(t *testing.T) {
	a, err := expand(segmentTemplate{
		Timescale: 1000,

		Timeline: []timelineEntry{
			{D: 4000, R: 1},
			{D: 1000},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	b, err := expand(segmentTemplate{
		Timescale: 90000,

		Timeline: []timelineEntry{
			{D: 360000, R: 1},
			{D: 90000},
		},
	})

	if err != nil || !aligned(a, b) {
		t.Fatalf("timeline=%v err=%v", b, err)
	}

	b[1].end += 0.1

	if aligned(a, b) {
		t.Fatal("misalignment accepted")
	}

	_, err = expand(segmentTemplate{
		Timeline: []timelineEntry{
			{D: 1, R: -1},
		},
	})

	if err == nil {
		t.Fatal("unbounded repeat accepted")
	}
}

func TestBrokenMP4(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"segment.m4s",
	)

	err := os.WriteFile(
		path,
		[]byte{
			0, 0, 0, 100,
			'm', 'o', 'o', 'f',
			1,
		},
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := checkMP4(path, false); err == nil {
		t.Fatal("truncated box accepted")
	}
}
