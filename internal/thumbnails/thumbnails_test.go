package thumbnails

import (
	"bytes"
	"context"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/plan"
)

func testRequest() Request {
	return Request{
		Plan: plan.Plan{
			Duration: 9 * time.Second,

			Video: plan.VideoPlan{
				SourceIndex: 0,

				Renditions: []plan.VideoRendition{
					{
						Width:  640,
						Height: 360,
					},
				},
			},
		},

		Options: DefaultOptions(),
	}
}

func TestLayout(t *testing.T) {
	r := testRequest()

	l, err := buildLayout(r)

	if err != nil ||
		l.width != 160 ||
		l.height != 90 ||
		l.count != 2 {
		t.Fatalf("layout=%+v err=%v", l, err)
	}

	r.Plan.Video.Renditions[0].Width = 360
	r.Plan.Video.Renditions[0].Height = 640

	l, err = buildLayout(r)

	if err != nil ||
		l.width != 90 ||
		l.height != 160 {
		t.Fatalf("layout=%+v err=%v", l, err)
	}

	r.Options.Interval = 0

	if _, err := buildLayout(r); err == nil {
		t.Fatal("invalid interval accepted")
	}
}

func TestAtlasAndIndex(t *testing.T) {
	r := testRequest()

	r.Options.Interval = time.Second
	r.Options.Columns = 2
	r.Options.Rows = 2

	l, err := buildLayout(r)

	if err != nil {
		t.Fatal(err)
	}

	w := newAtlasWriter(t.TempDir(), l)

	raw := bytes.Repeat(
		[]byte{240, 20, 10},
		l.width*l.height*l.count,
	)

	for len(raw) > 0 {
		k := min(4097, len(raw))

		n, err := w.Write(raw[:k])

		if err != nil || n != k {
			t.Fatalf("write %d: %v", n, err)
		}

		raw = raw[k:]
	}

	if err := w.finish(); err != nil {
		t.Fatal(err)
	}

	if w.count != 9 || w.atlases != 3 {
		t.Fatalf(
			"frames=%d atlases=%d",
			w.count,
			w.atlases,
		)
	}

	f, err := os.Open(
		filepath.Join(
			w.dir,
			"sprite-0003.jpg",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer f.Close()

	img, err := jpeg.Decode(f)

	if err != nil {
		t.Fatal(err)
	}

	if img.Bounds().Dx() != 320 ||
		img.Bounds().Dy() != 90 {
		t.Fatal(img.Bounds())
	}

	red, green, blue, _ :=
		img.At(30, 30).RGBA()

	if red <= green || red <= blue {
		t.Fatal("RGB pixels not preserved")
	}

	var index bytes.Buffer

	if err := writeCues(
		&index,
		l,
		w.count,
	); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		index.String(),
		"00:00:08.000 --> 00:00:09.000\n"+
			"sprite-0003.jpg#xywh=0,0,160,90",
	) || !strings.Contains(
		index.String(),
		"sprite-0001.jpg#xywh=160,90,160,90",
	) {
		t.Fatal(index.String())
	}
}

func TestIncompleteFrame(t *testing.T) {
	l, err := buildLayout(testRequest())

	if err != nil {
		t.Fatal(err)
	}

	w := newAtlasWriter(t.TempDir(), l)

	if _, err := w.Write(
		[]byte{1, 2},
	); err != nil {
		t.Fatal(err)
	}

	if err := w.finish(); err == nil {
		t.Fatal("partial frame accepted")
	}
}

func TestGraph(t *testing.T) {
	g, err := pipeline.NewGraph(
		pipeline.Task{
			ID: "encode",

			Run: func(context.Context) error {
				return nil
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	g2, err := AppendTask(
		g,

		NewFFmpeg(
			process.ExecRunner{},
			"",
		),

		testRequest(),

		resources.Budget{
			CPUThreads: 2,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(g.Tasks()) != 1 ||
		len(g2.Tasks()) != 2 ||
		g2.Tasks()[1].ID != "sprites" ||
		len(g2.Tasks()[1].DependsOn) != 0 {
		t.Fatal("invalid graph composition")
	}
}

func TestSpritesReal(t *testing.T) {
	if os.Getenv("VECTRA_TEST_SPRITES") != "1" {
		t.Skip("VECTRA_TEST_SPRITES not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Minute,
	)

	defer cancel()

	r := testRequest()

	r.Source = filepath.Join(
		t.TempDir(),
		"source.mp4",
	)

	out, err := exec.CommandContext(
		ctx,
		"ffmpeg",

		"-v", "error",
		"-f", "lavfi",
		"-i", "testsrc2=size=640x360:rate=25",
		"-t", "9",
		"-c:v", "libx264",
		"-threads:v", "2",
		r.Source,
	).CombinedOutput()

	if err != nil {
		t.Fatalf(
			"fixture: %v: %s",
			err,
			out,
		)
	}

	r.Directory = t.TempDir()

	if dir := os.Getenv(
		"VECTRA_TEST_SPRITES_OUTPUT",
	); dir != "" {
		r.Directory = dir
	}

	r.Options.Interval = time.Second
	r.Options.Columns = 2
	r.Options.Rows = 2

	result, err := NewFFmpeg(
		process.ExecRunner{},
		"",
	).Generate(ctx, r)

	if err != nil {
		t.Fatal(err)
	}

	if result.FrameCount != 9 ||
		result.AtlasCount != 3 ||
		result.Width != 160 ||
		result.Height != 90 {
		t.Fatalf("result=%+v", result)
	}

	data, err := os.ReadFile(result.Index)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(
		string(data),
		" --> ",
	) != 9 {
		t.Fatal(string(data))
	}

	t.Logf("result=%+v", result)
}
