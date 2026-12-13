package packaging

import (
	"context"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/artifacts"
	"github.com/chi2l3s/vectra/internal/planner"
	"github.com/chi2l3s/vectra/internal/probe"
	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/scheduler"
	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/internal/transcode"
	"github.com/chi2l3s/vectra/media"
)

func TestDASHReal(t *testing.T) {
	source := os.Getenv(
		"VECTRA_TEST_DASH_SOURCE",
	)

	if source == "" {
		t.Skip("VECTRA_TEST_DASH_SOURCE not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	runner := process.ExecRunner{}

	// 1. Media Probe.

	prober := probe.NewFFprobe(runner, "")

	metadata, err := prober.Probe(
		ctx,
		source,
	)

	if err != nil {
		t.Fatal(err)
	}

	// 2. Quality Planner.

	p, err := planner.Build(
		metadata,
		media.StandardProfile(),
	)

	if err != nil {
		t.Fatal(err)
	}

	// 3. Transcode Graph.

	encoder := transcode.NewFFmpeg(
		runner,
		"",
	)

	destination := filepath.Join(
		t.TempDir(),
		"movie",
	)

	if output := os.Getenv(
		"VECTRA_TEST_PACKAGE_OUTPUT",
	); output != "" {
		destination = output
	}

	workspace, err := artifacts.NewWorkspace(
		destination,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Error(err)
		}
	})

	encodedDir := workspace.Encoded()

	g, encodedArtifacts, err := transcode.BuildGraph(
		encoder,
		source,
		encodedDir,
		p,

		transcode.Options{
			GroupSize: 2,

			VideoBudget: resources.Budget{
				CPUThreads: 4,
				MemoryMiB:  2048,
				IOSlots:    1,
			},

			AudioBudget: resources.Budget{
				CPUThreads: 1,
				MemoryMiB:  256,
				IOSlots:    1,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	// 4. DASH Packaging Graph.

	dashDir := workspace.Media()

	packager := NewShaka(
		runner,
		"",
	)

	g, err = AppendTask(
		g,
		packager,

		Request{
			Artifacts:       encodedArtifacts,
			Directory:       dashDir,
			SegmentDuration: p.SegmentDuration,
		},

		resources.Budget{
			CPUThreads: 2,
			MemoryMiB:  512,
			IOSlots:    2,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	spriteDir := workspace.Thumbnails()

	g, err = thumbnails.AppendTask(
		g,

		thumbnails.NewFFmpeg(
			runner,
			"",
		),

		thumbnails.Request{
			Source:    source,
			Directory: spriteDir,
			Plan:      p,
			Options:   thumbnails.DefaultOptions(),
		},

		resources.Budget{
			CPUThreads: 2,
			MemoryMiB:  512,
			IOSlots:    1,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	// 5. Scheduler.

	pool, err := resources.NewPool(
		resources.Budget{
			CPUThreads: 8,
			MemoryMiB:  8192,
			IOSlots:    4,
		},
		4,
	)

	if err != nil {
		t.Fatal(err)
	}

	sched, err := scheduler.New(pool)

	if err != nil {
		t.Fatal(err)
	}

	result, err := sched.Run(ctx, g)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(
		filepath.Join(
			spriteDir,
			thumbnails.IndexName,
		),
	); err != nil {
		t.Fatal(err)
	}

	for id, task := range result.Tasks {
		t.Logf(
			"%s: %s (%s)",
			id,
			task.Status,
			task.Duration,
		)

		if task.Status != scheduler.Succeeded {
			t.Fatalf(
				"task %s failed: %v",
				id,
				task.Err,
			)
		}
	}

	// 6. Manifest validation.

	manifest := filepath.Join(
		dashDir,
		ManifestName,
	)

	data, err := os.ReadFile(manifest)

	if err != nil {
		t.Fatal(err)
	}

	var mpd struct {
		Type string `xml:"type,attr"`

		Representations []struct {
			ID string `xml:"id,attr"`
		} `xml:"Period>AdaptationSet>Representation"`
	}

	if err := xml.Unmarshal(data, &mpd); err != nil {
		t.Fatal(err)
	}

	expected := len(encodedArtifacts.Video) +
		len(encodedArtifacts.Audio)

	if mpd.Type != "static" ||
		len(mpd.Representations) != expected {
		t.Fatalf(
			"unexpected MPD: %+v",
			mpd,
		)
	}

	// 7. Check video segment counts.

	referenceCount := -1

	for _, v := range encodedArtifacts.Video {
		pattern := filepath.Join(
			dashDir,
			"video",
			v.Rendition.ID,
			"segment-*.m4s",
		)

		segments, err := filepath.Glob(pattern)

		if err != nil {
			t.Fatal(err)
		}

		if len(segments) == 0 {
			t.Fatal("no media segments")
		}

		if referenceCount == -1 {
			referenceCount = len(segments)
		}

		if referenceCount != len(segments) {
			t.Fatal("video segment counts differ")
		}

		t.Logf(
			"%s: %d segments",
			v.Rendition.ID,
			len(segments),
		)
	}

	t.Logf("DASH manifest: %s", manifest)

	published, err := artifacts.Finalize(
		ctx,
		workspace,
		p,
		thumbnails.DefaultOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		published.Manifest,
		published.Metadata,
		published.ThumbnailIndex,
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}

	t.Logf(
		"published package: %s",
		published.Directory,
	)

	t.Logf(
		"manifest: %s",
		published.Manifest,
	)

	t.Logf(
		"metadata: %s",
		published.Metadata,
	)
}
