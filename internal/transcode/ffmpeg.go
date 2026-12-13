package transcode

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chi2l3s/vectra/internal/process"
)

type FFmpeg struct {
	runner process.Runner
	binary string
}

var _ Encoder = (*FFmpeg)(nil)

func NewFFmpeg(
	runner process.Runner,
	binary string,
) *FFmpeg {
	if binary == "" {
		binary = "ffmpeg"
	}

	return &FFmpeg{
		runner: runner,
		binary: binary,
	}
}

func inputArgs(source string) ([]string, error) {
	if strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("source is required")
	}

	path, err := filepath.Abs(source)

	if err != nil {
		return nil, err
	}

	return []string{
		"-hide_banner",
		"-loglevel", "error",
		"-nostdin",
		"-n",
		"-nostats",

		"-progress", "pipe:1",
		"-stats_period", "0.5",

		"-filter_complex_threads", "1",
		"-filter_threads", "1",
		"-threads", "1",

		"-protocol_whitelist", "file",
		"-i", path,
	}, nil
}

func (f *FFmpeg) run(
	ctx context.Context,
	args []string,
	notify func(Progress),
) error {
	if f.runner == nil {
		return fmt.Errorf(
			"process runner is required",
		)
	}

	result, err := f.runner.Run(
		ctx,
		process.Command{
			Name: f.binary,
			Args: args,

			Stdout: &progressWriter{
				notify: notify,
			},
		},
	)

	if err != nil {
		return fmt.Errorf(
			"ffmpeg: %w; stderr: %s",
			err,
			result.StderrTail,
		)
	}

	return nil
}
