package transcode

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/scheduler"
	"github.com/chi2l3s/vectra/media"
	"github.com/chi2l3s/vectra/plan"
)

func TestProgress(t *testing.T) {
	var got []Progress

	w := progressWriter{
		notify: func(p Progress) {
			got = append(got, p)
		},
	}

	for _, s := range []string{
		"frame=12\nout_time_",
		"us=1500000\nspeed=2.5x\nprogress=continue\n",
		"progress=end\n",
	} {
		if _, err := w.Write(
			[]byte(s),
		); err != nil {
			t.Fatal(err)
		}
	}

	if len(got) != 2 ||
		got[0].Frame != 12 ||
		got[0].Encoded != 1500*time.Millisecond ||
		got[0].Speed != 2.5 ||
		!got[1].End {

		t.Fatalf("progress=%+v", got)
	}

	if _, err := w.Write(
		[]byte(strings.Repeat("x", 4097)),
	); err == nil {
		t.Fatal("expected line limit")
	}
}

func testPlan() plan.Plan {
	return plan.Plan{
		SegmentDuration: 4 * time.Second,

		Video: plan.VideoPlan{
			SourceIndex: 0,

			Timing: plan.VideoTiming{
				FrameRate: media.Rational{
					Num: 30000,
					Den: 1001,
				},

				MaxGOPFrames: 120,
			},

			Renditions: []plan.VideoRendition{
				{
					ID:          "h264-256x144",
					Codec:       "h264",
					Width:       256,
					Height:      144,
					BitrateKbps: 150,
				},
				{
					ID:          "h264-426x240",
					Codec:       "h264",
					Width:       426,
					Height:      240,
					BitrateKbps: 350,
				},
				{
					ID:          "h264-640x360",
					Codec:       "h264",
					Width:       640,
					Height:      360,
					BitrateKbps: 650,
				},
			},
		},

		Audio: []plan.AudioRendition{
			{
				SourceIndex: 1,
				SampleRate:  48000,
				Channels:    1,
				BitrateKbps: 96,
			},
		},
	}
}

func TestTranscodeReal(t *testing.T) {
	source := os.Getenv("VECTRA_TEST_VIDEO")

	if source == "" {
		t.Skip("VECTRA_TEST_VIDEO not set")
	}

	dir := t.TempDir()

	if output := os.Getenv(
		"VECTRA_TEST_OUTPUT",
	); output != "" {
		dir = output
	}

	p := testPlan()

	backend := NewFFmpeg(
		process.ExecRunner{},
		"",
	)

	g, artifacts, err := BuildGraph(
		backend,
		source,
		dir,
		p,

		Options{
			GroupSize: 2,

			VideoBudget: resources.Budget{
				CPUThreads: 4,
			},

			AudioBudget: resources.Budget{
				CPUThreads: 1,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(g.Tasks()) != 3 {
		t.Fatal("expected 3 tasks")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Minute,
	)
	defer cancel()

	pool, err := resources.NewPool(
		resources.Budget{
			CPUThreads: 8,
		},
		3,
	)

	if err != nil {
		t.Fatal(err)
	}

	sched, err := scheduler.New(pool)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := sched.Run(ctx, g); err != nil {
		t.Fatal(err)
	}

	var reference []string

	for _, v := range artifacts.Video {
		out, err := exec.CommandContext(
			ctx,
			"ffprobe",

			"-v", "error",
			"-select_streams", "v:0",
			"-skip_frame", "nokey",
			"-show_frames",

			"-show_entries",
			"frame=best_effort_timestamp_time",

			"-of", "json",
			v.Path,
		).Output()

		if err != nil {
			t.Fatal(err)
		}

		var doc struct {
			Frames []struct {
				Time string `json:"best_effort_timestamp_time"`
			} `json:"frames"`
		}

		if err := json.Unmarshal(
			out, &doc,
		); err != nil {
			t.Fatal(err)
		}

		var keys []string

		for _, f := range doc.Frames {
			keys = append(keys, f.Time)
		}

		if len(keys) < 3 {
			t.Fatalf(
				"not enough keys: %v", keys,
			)
		}

		if reference == nil {
			reference = keys
		} else if !reflect.DeepEqual(
			reference, keys,
		) {
			t.Fatalf(
				"keyframes differ: %v vs %v",
				reference,
				keys,
			)
		}

		t.Log(v.Path, keys)
	}

	if _, err := os.Stat(
		artifacts.Audio[0].Path,
	); err != nil {
		t.Fatal(err)
	}
}
