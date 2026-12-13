package transcode

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/plan"
)

type Options struct {
	GroupSize   int
	VideoBudget resources.Budget
	AudioBudget resources.Budget
	OnProgress  func(taskID string, p Progress)
}

type Artifacts struct {
	Video []VideoOutput
	Audio []AudioOutput
}

func BuildGraph(
	encoder Encoder,
	source string,
	dir string,
	p plan.Plan,
	opt Options,
) (*pipeline.Graph, Artifacts, error) {
	var artifacts Artifacts

	if encoder == nil ||
		strings.TrimSpace(source) == "" ||
		strings.TrimSpace(dir) == "" ||
		len(p.Video.Renditions) == 0 ||
		opt.GroupSize <= 0 ||
		opt.VideoBudget.CPUThreads < 3 ||
		opt.VideoBudget.CPUThreads > 2147483647 ||
		int64(opt.GroupSize) >
			opt.VideoBudget.CPUThreads-2 {

		return nil, artifacts, fmt.Errorf(
			"invalid transcode options or plan",
		)
	}

	if len(p.Audio) > 0 &&
		opt.AudioBudget.CPUThreads < 1 {
		return nil, artifacts, fmt.Errorf(
			"audio CPU budget required",
		)
	}

	dir, err := filepath.Abs(dir)

	if err != nil {
		return nil, artifacts, err
	}

	source, err = filepath.Abs(source)

	if err != nil {
		return nil, artifacts, err
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return nil, artifacts, err
	}

	if len(entries) != 0 {
		return nil, artifacts, fmt.Errorf(
			"transcode directory must be empty",
		)
	}

	seen := map[string]bool{}

	for _, v := range p.Video.Renditions {
		if !validID(v.ID) {
			return nil, Artifacts{}, fmt.Errorf(
				"invalid rendition ID %q", v.ID,
			)
		}

		path := filepath.Join(
			dir,
			"video-"+v.ID+".mp4",
		)

		key := strings.ToLower(path)

		if seen[key] {
			return nil, Artifacts{}, fmt.Errorf(
				"duplicate output %s", path,
			)
		}

		seen[key] = true

		artifacts.Video = append(
			artifacts.Video,
			VideoOutput{v, path},
		)
	}

	for _, a := range p.Audio {
		path := filepath.Join(
			dir,
			fmt.Sprintf(
				"audio-%d.mp4",
				a.SourceIndex,
			),
		)

		if seen[path] {
			return nil, Artifacts{}, fmt.Errorf(
				"duplicate output %s", path,
			)
		}

		seen[path] = true

		artifacts.Audio = append(
			artifacts.Audio,
			AudioOutput{a, path},
		)
	}

	notify := func(id string) func(Progress) {
		return func(p Progress) {
			if opt.OnProgress != nil {
				opt.OnProgress(id, p)
			}
		}
	}

	var tasks []pipeline.Task

	for i := 0; i < len(artifacts.Video); {
		end := i + min(
			opt.GroupSize,
			len(artifacts.Video)-i,
		)

		id := fmt.Sprintf(
			"video-%d",
			len(tasks),
		)

		r := VideoRequest{
			Source:          source,
			SourceIndex:     p.Video.SourceIndex,
			Timing:          p.Video.Timing,
			SegmentDuration: p.SegmentDuration,

			Outputs: append(
				[]VideoOutput(nil),
				artifacts.Video[i:end]...,
			),

			EncoderThreads: int(
				opt.VideoBudget.CPUThreads-2,
			) / (end - i),

			OnProgress: notify(id),
		}

		tasks = append(tasks, pipeline.Task{
			ID:        id,
			Resources: opt.VideoBudget,

			Run: func(ctx context.Context) error {
				return encoder.EncodeVideo(ctx, r)
			},
		})

		i = end
	}

	for _, a := range artifacts.Audio {
		id := fmt.Sprintf(
			"audio-%d",
			a.Rendition.SourceIndex,
		)

		r := AudioRequest{
			Source:     source,
			Outputs:    []AudioOutput{a},
			OnProgress: notify(id),
		}

		tasks = append(tasks, pipeline.Task{
			ID:        id,
			Resources: opt.AudioBudget,

			Run: func(ctx context.Context) error {
				return encoder.EncodeAudio(ctx, r)
			},
		})
	}

	g, err := pipeline.NewGraph(tasks...)

	if err != nil {
		return nil, Artifacts{}, err
	}

	return g, artifacts, nil
}

func validID(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}

	for _, c := range s {
		if !(c >= 'a' && c <= 'z' ||
			c >= '0' && c <= '9' ||
			c == '-' ||
			c == '_') {
			return false
		}
	}

	return true
}
