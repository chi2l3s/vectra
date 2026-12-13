package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/chi2l3s/vectra/engine"
	"github.com/chi2l3s/vectra/media"
)

func runProcess(
	ctx context.Context,
	args []string,
) error {
	fs := flag.NewFlagSet(
		"process",
		flag.ContinueOnError,
	)

	o := engine.DefaultOptions()
	thumb := engine.DefaultThumbnailOptions()
	profile := media.StandardProfile()

	var output string
	var quiet bool

	fs.StringVar(
		&output, "output", "",
		"destination directory (must not exist)",
	)

	fs.Int64Var(
		&o.CPUThreads, "cpu", o.CPUThreads,
		"CPU budget",
	)

	fs.Int64Var(
		&o.MemoryMiB, "memory", o.MemoryMiB,
		"memory budget in MiB",
	)

	fs.Int64Var(
		&o.IOSlots, "io", o.IOSlots,
		"I/O slots",
	)

	fs.IntVar(
		&o.MaxParallel, "parallel", o.MaxParallel,
		"maximum concurrent tasks",
	)

	fs.IntVar(
		&o.GroupSize, "group-size", o.GroupSize,
		"renditions per FFmpeg group (0 = auto)",
	)

	fs.Int64Var(
		&o.VideoThreads, "video-threads",
		o.VideoThreads,
		"CPU budget per video group (0 = auto)",
	)

	fs.DurationVar(
		&profile.SegmentDuration, "segment",
		profile.SegmentDuration,
		"target DASH segment duration",
	)

	fs.DurationVar(
		&thumb.Interval, "thumbnail-interval",
		thumb.Interval,
		"thumbnail interval",
	)

	fs.BoolVar(
		&quiet, "quiet", false,
		"suppress progress events",
	)

	bindToolFlags(fs, &o)

	fs.Usage = func() {
		fmt.Fprintln(
			fs.Output(),
			"Usage: vectra process <source> --output <directory> [options]",
		)

		fs.PrintDefaults()
	}

	if len(args) == 0 {
		fs.Usage()
		return fmt.Errorf("source is required")
	}

	if args[0] == "-h" || args[0] == "--help" {
		fs.Usage()
		return nil
	}

	if strings.HasPrefix(args[0], "-") {
		return fmt.Errorf(
			"source must precede options",
		)
	}

	source := args[0]

	if err := fs.Parse(args[1:]); err != nil {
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

	r := engine.Request{
		Source:      source,
		Destination: output,
		Profile:     profile,
		Thumbnails:  thumb,
	}

	if err := r.Validate(); err != nil {
		return err
	}

	if !quiet {
		r.OnEvent = consoleEvent
	}

	worker, err := engine.New(o)

	if err != nil {
		return err
	}

	result, err := worker.Process(ctx, r)

	if err != nil {
		return err
	}

	if result.CleanupWarning != "" {
		fmt.Fprintln(
			os.Stderr,
			"warning:",
			result.CleanupWarning,
		)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")

	return enc.Encode(result)
}
