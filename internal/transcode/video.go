package transcode

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func (f *FFmpeg) EncodeVideo(
	ctx context.Context,
	r VideoRequest,
) error {
	args, err := videoArgs(r)

	if err != nil {
		return err
	}

	return f.run(ctx, args, r.OnProgress)
}

func videoArgs(
	r VideoRequest,
) ([]string, error) {
	if r.SourceIndex < 0 ||
		len(r.Outputs) == 0 ||
		!r.Timing.FrameRate.Valid() ||
		r.Timing.MaxGOPFrames <= 0 ||
		r.SegmentDuration <= 0 ||
		r.EncoderThreads <= 0 {
		return nil, fmt.Errorf(
			"invalid video request",
		)
	}

	args, err := inputArgs(r.Source)

	if err != nil {
		return nil, err
	}

	fps := r.Timing.FrameRate

	graph := fmt.Sprintf(
		"[0:%d]fps=fps=%d/%d:start_time=0",
		r.SourceIndex,
		fps.Num,
		fps.Den,
	)

	if len(r.Outputs) > 1 {
		graph += fmt.Sprintf(
			",split=%d",
			len(r.Outputs),
		)
	}

	for i := range r.Outputs {
		graph += fmt.Sprintf("[in%d]", i)
	}

	for i, o := range r.Outputs {
		v := o.Rendition

		if v.Codec != "h264" ||
			v.Width < 2 ||
			v.Height < 2 ||
			v.Width%2 != 0 ||
			v.Height%2 != 0 ||
			v.BitrateKbps <= 0 ||
			v.BitrateKbps > 1000000 ||
			strings.TrimSpace(o.Path) == "" {

			return nil, fmt.Errorf(
				"invalid rendition: %+v", v,
			)
		}

		graph += fmt.Sprintf(
			";[in%d]scale=%d:%d:flags=lanczos,"+
				"setsar=1,format=yuv420p[v%d]",
			i,
			v.Width,
			v.Height,
			i,
		)
	}

	args = append(
		args,
		"-filter_complex", graph,
	)

	keyframes := fmt.Sprintf(
		"expr:gte(t,n_forced*%s)",
		strconv.FormatFloat(
			r.SegmentDuration.Seconds(),
			'f',
			9,
			64,
		),
	)

	for i, o := range r.Outputs {
		v := o.Rendition

		path, err := filepath.Abs(o.Path)

		if err != nil {
			return nil, err
		}

		args = append(
			args,

			"-map", fmt.Sprintf("[v%d]", i),
			"-an",
			"-sn",
			"-dn",

			"-map_metadata", "-1",
			"-map_chapters", "-1",

			"-c:v", "libx264",
			"-preset", "veryfast",
			"-threads:v", strconv.Itoa(
				r.EncoderThreads,
			),

			"-pix_fmt", "yuv420p",

			"-b:v", fmt.Sprintf(
				"%dk", v.BitrateKbps,
			),

			"-maxrate", fmt.Sprintf(
				"%dk", v.BitrateKbps*3/2,
			),

			"-bufsize", fmt.Sprintf(
				"%dk", v.BitrateKbps*2,
			),

			"-g", strconv.Itoa(
				r.Timing.MaxGOPFrames,
			),

			"-x264-params",
			"open-gop=0:scenecut=0",

			"-forced-idr", "1",
			"-force_key_frames", keyframes,

			"-fps_mode", "passthrough",

			"-f", "mp4",
			path,
		)
	}

	return args, nil
}
