package transcode

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func (f *FFmpeg) EncodeAudio(
	ctx context.Context,
	r AudioRequest,
) error {
	args, err := audioArgs(r)

	if err != nil {
		return err
	}

	return f.run(ctx, args, r.OnProgress)
}

func audioArgs(
	r AudioRequest,
) ([]string, error) {
	if len(r.Outputs) == 0 {
		return nil, fmt.Errorf("no audio outputs")
	}

	args, err := inputArgs(r.Source)

	if err != nil {
		return nil, err
	}

	for _, o := range r.Outputs {
		a := o.Rendition

		if a.SourceIndex < 0 ||
			a.SampleRate != 48000 ||
			(a.Channels != 1 && a.Channels != 2) ||
			a.BitrateKbps <= 0 ||
			a.BitrateKbps > 512 ||
			strings.TrimSpace(o.Path) == "" {

			return nil, fmt.Errorf(
				"invalid audio rendition: %+v", a,
			)
		}

		path, err := filepath.Abs(o.Path)

		if err != nil {
			return nil, err
		}

		args = append(
			args,

			"-map", fmt.Sprintf(
				"0:%d", a.SourceIndex,
			),

			"-vn",
			"-sn",
			"-dn",

			"-map_metadata", "-1",
			"-map_chapters", "-1",

			"-c:a", "aac",
			"-profile:a", "aac_low",
			"-threads:a", "1",

			"-b:a", fmt.Sprintf(
				"%dk", a.BitrateKbps,
			),

			"-ac", strconv.Itoa(a.Channels),
			"-ar", strconv.Itoa(a.SampleRate),

			"-af",
			"aresample=48000:async=1:first_pts=0",
		)

		if a.Language != "" {
			args = append(
				args,
				"-metadata:s:a:0",
				"language="+a.Language,
			)
		}

		if a.Title != "" {
			args = append(
				args,
				"-metadata:s:a:0",
				"title="+a.Title,
			)
		}

		args = append(
			args,
			"-f", "mp4",
			path,
		)
	}

	return args, nil
}
