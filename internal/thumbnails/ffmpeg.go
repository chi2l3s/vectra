package thumbnails

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chi2l3s/vectra/internal/process"
)

type FFmpeg struct {
	runner process.Runner
	binary string
}

var _ Generator = (*FFmpeg)(nil)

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

func (f *FFmpeg) Generate(
	ctx context.Context,
	r Request,
) (Result, error) {
	if f.runner == nil ||
		strings.TrimSpace(r.Source) == "" ||
		strings.TrimSpace(r.Directory) == "" {
		return Result{}, fmt.Errorf(
			"invalid thumbnail request or runner",
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	l, err := buildLayout(r)

	if err != nil {
		return Result{}, err
	}

	source, err := filepath.Abs(r.Source)

	if err != nil {
		return Result{}, err
	}

	dir, err := filepath.Abs(r.Directory)

	if err != nil {
		return Result{}, err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return Result{}, err
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return Result{}, err
	}

	if len(entries) != 0 {
		return Result{}, fmt.Errorf(
			"thumbnail directory must be empty",
		)
	}

	filter := fmt.Sprintf(
		"fps=fps=1000/%d:start_time=0:"+
			"round=up:eof_action=pass,"+
			"scale=%d:%d:flags=lanczos,"+
			"setsar=1,format=rgb24",
		l.intervalMS,
		l.width,
		l.height,
	)

	w := newAtlasWriter(dir, l)

	res, err := f.runner.Run(
		ctx,
		process.Command{
			Name: f.binary,

			Args: []string{
				"-hide_banner",
				"-loglevel", "error",
				"-nostdin",
				"-xerror",

				"-filter_threads", "1",
				"-threads", "1",

				"-protocol_whitelist", "file",
				"-i", source,

				"-map", fmt.Sprintf(
					"0:%d",
					r.Plan.Video.SourceIndex,
				),

				"-an",
				"-sn",
				"-dn",

				"-vf", filter,

				"-frames:v", strconv.Itoa(
					l.count,
				),

				"-c:v", "rawvideo",
				"-pix_fmt", "rgb24",
				"-threads:v", "1",
				"-fps_mode", "passthrough",

				"-f", "rawvideo",
				"pipe:1",
			},

			Stdout: w,
		},
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"thumbnail extraction: %w; stderr: %s",
			err,
			res.StderrTail,
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	if err := w.finish(); err != nil {
		return Result{}, err
	}

	if err := writeIndex(
		dir,
		l,
		w.count,
	); err != nil {
		return Result{}, err
	}

	return Result{
		Directory:  dir,
		Index:      filepath.Join(dir, IndexName),
		Width:      l.width,
		Height:     l.height,
		FrameCount: w.count,
		AtlasCount: w.atlases,
	}, nil
}
