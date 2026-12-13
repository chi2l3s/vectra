package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/chi2l3s/vectra/engine"
)

func bindToolFlags(
	fs *flag.FlagSet,
	o *engine.Options,
) {
	fs.StringVar(
		&o.FFmpegPath, "ffmpeg", o.FFmpegPath,
		"FFmpeg executable",
	)

	fs.StringVar(
		&o.FFprobePath, "ffprobe", o.FFprobePath,
		"FFprobe executable",
	)

	fs.StringVar(
		&o.PackagerPath, "packager", o.PackagerPath,
		"Shaka Packager executable",
	)
}

func runDoctor(
	ctx context.Context,
	args []string,
) error {
	fs := flag.NewFlagSet(
		"doctor",
		flag.ContinueOnError,
	)

	var o engine.Options

	bindToolFlags(fs, &o)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if fs.NArg() != 0 {
		return fmt.Errorf(
			"unexpected argument %q",
			fs.Arg(0),
		)
	}

	var failed bool

	for _, tool := range engine.CheckTools(ctx, o) {
		if tool.Err != nil {
			fmt.Printf(
				"[FAIL] %s: %v\n",
				tool.Name,
				tool.Err,
			)

			failed = true

			continue
		}

		fmt.Printf(
			"[ OK ] %s\n       %s\n       %s\n",
			tool.Name,
			tool.Path,
			tool.Version,
		)
	}

	if failed {
		return fmt.Errorf(
			"one or more media tools unavailable",
		)
	}

	return nil
}
