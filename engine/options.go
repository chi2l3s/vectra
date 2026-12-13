package engine

import (
	"fmt"
	"runtime"
)

type Options struct {
	CPUThreads  int64
	MemoryMiB   int64
	IOSlots     int64
	MaxParallel int
	MaxJobs     int

	GroupSize    int
	VideoThreads int64

	FFmpegPath   string
	FFprobePath  string
	PackagerPath string
}

func DefaultOptions() Options {
	return Options{
		CPUThreads: int64(
			max(3, runtime.GOMAXPROCS(0)),
		),

		MemoryMiB:   8192,
		IOSlots:     4,
		MaxParallel: 4,
		MaxJobs:     2,
	}
}

func normalizeOptions(o Options) (Options, error) {
	d := DefaultOptions()

	if o.CPUThreads == 0 {
		o.CPUThreads = d.CPUThreads
	}

	if o.MemoryMiB == 0 {
		o.MemoryMiB = d.MemoryMiB
	}

	if o.IOSlots == 0 {
		o.IOSlots = d.IOSlots
	}

	if o.MaxParallel == 0 {
		o.MaxParallel = d.MaxParallel
	}

	if o.MaxJobs == 0 {
		o.MaxJobs = d.MaxJobs
	}

	if o.VideoThreads == 0 {
		o.VideoThreads = min(o.CPUThreads, 6)
	}

	if o.GroupSize == 0 {
		o.GroupSize = int(
			max(1, min(2, o.VideoThreads-2)),
		)
	}

	if o.CPUThreads < 3 ||
		o.CPUThreads > 2147483647 ||
		o.MemoryMiB < 2048 ||
		o.IOSlots < 2 ||
		o.MaxParallel < 1 ||
		o.MaxParallel > 1024 ||
		o.MaxJobs < 1 ||
		o.MaxJobs > 1024 ||
		o.VideoThreads < 3 ||
		o.VideoThreads > o.CPUThreads ||
		o.GroupSize < 1 ||
		int64(o.GroupSize) > o.VideoThreads-2 {

		return Options{}, fmt.Errorf(
			"invalid worker resource configuration",
		)
	}

	return o, nil
}
