package packaging

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/internal/transcode"
	"github.com/chi2l3s/vectra/plan"
)

type runnerFunc func(
	context.Context,
	process.Command,
) (process.Result, error)

func (f runnerFunc) Run(
	ctx context.Context,
	c process.Command,
) (process.Result, error) {
	return f(ctx, c)
}

func testRequest(t *testing.T) Request {
	t.Helper()

	base := t.TempDir()

	input := filepath.Join(base, "input.mp4")

	if err := os.WriteFile(
		input,
		[]byte("fixture"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	return Request{
		Directory: filepath.Join(base, "dash"),

		SegmentDuration: 4 * time.Second,

		Artifacts: transcode.Artifacts{
			Video: []transcode.VideoOutput{
				{
					Rendition: plan.VideoRendition{
						ID: "h264-640x360",
					},
					Path: input,
				},
			},

			Audio: []transcode.AudioOutput{
				{
					Rendition: plan.AudioRendition{
						SourceIndex: 1,
						Language:    "rus",
						Default:     true,
					},
					Path: input,
				},
			},
		},
	}
}

func TestShakaCommand(t *testing.T) {
	r := testRequest(t)

	runner := runnerFunc(func(
		_ context.Context,
		c process.Command,
	) (process.Result, error) {
		if c.Name != "packager" ||
			c.Dir != r.Directory ||
			len(c.Args) != 11 ||
			!strings.Contains(
				c.Args[0],
				"segment-$Number$.m4s",
			) ||
			!strings.Contains(
				c.Args[1],
				"language=rus,dash_roles=main,dash_label=audio-1",
			) ||
			!strings.Contains(
				strings.Join(c.Args, " "),
				"--generate_static_live_mpd --mpd_output manifest.mpd",
			) {
			t.Fatalf(
				"unexpected command: %+v", c,
			)
		}

		for _, folder := range []string{
			"video/h264-640x360",
			"audio/audio-1",
		} {
			for _, file := range []string{
				"init.mp4",
				"segment-1.m4s",
			} {
				err := os.WriteFile(
					filepath.Join(
						c.Dir, folder, file,
					),
					[]byte("fixture"),
					0600,
				)

				if err != nil {
					t.Fatal(err)
				}
			}
		}

		err := os.WriteFile(
			filepath.Join(c.Dir, ManifestName),
			[]byte(
				`<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" type="static"><Period/></MPD>`,
			),
			0600,
		)

		return process.Result{}, err
	})

	s := NewShaka(runner, "")

	out, err := s.Package(
		context.Background(),
		r,
	)

	if err != nil ||
		out.Manifest != filepath.Join(
			r.Directory, ManifestName,
		) {
		t.Fatalf(
			"result=%+v err=%v",
			out, err,
		)
	}

	if _, err := s.Package(
		context.Background(),
		r,
	); err == nil {
		t.Fatal(
			"expected nonempty directory error",
		)
	}
}

func TestDescriptorValidation(t *testing.T) {
	r := testRequest(t)

	r.Artifacts.Video[0].Rendition.ID =
		"../escape"

	if _, err := buildDescriptors(r); err == nil {
		t.Fatal("expected invalid ID")
	}

	r = testRequest(t)

	r.Artifacts.Video = append(
		r.Artifacts.Video,
		r.Artifacts.Video[0],
	)

	if _, err := buildDescriptors(r); err == nil {
		t.Fatal("expected duplicate ID")
	}
}

func TestShakaFailure(t *testing.T) {
	r := testRequest(t)

	s := NewShaka(
		runnerFunc(func(
			context.Context,
			process.Command,
		) (process.Result, error) {
			return process.Result{},
				context.Canceled
		}),
		"",
	)

	_, err := s.Package(
		context.Background(),
		r,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
}

func TestAppendTask(t *testing.T) {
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

	r := testRequest(t)

	s := NewShaka(
		process.ExecRunner{},
		"",
	)

	combined, err := AppendTask(
		g,
		s,
		r,
		resources.Budget{
			CPUThreads: 1,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	tasks := combined.Tasks()

	if len(g.Tasks()) != 1 ||
		len(tasks) != 2 ||
		tasks[1].ID != "dash-package" ||
		len(tasks[1].DependsOn) != 1 ||
		tasks[1].DependsOn[0] != "encode" {
		t.Fatal("invalid graph composition")
	}
}

func TestUndefinedLanguage(t *testing.T) {
	for _, lang := range []string{
		"",
		"und",
		"UND",
		"invalid!",
	} {
		t.Run(lang, func(t *testing.T) {
			r := testRequest(t)
			r.Artifacts.Audio[0].Rendition.Language = lang

			descriptors, err := buildDescriptors(r)

			if err != nil {
				t.Fatal(err)
			}

			if strings.Contains(
				descriptors[1].arg,
				"language=",
			) {
				t.Fatalf(
					"unexpected language override: %s",
					descriptors[1].arg,
				)
			}
		})
	}
}
