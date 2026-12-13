package resources

import "fmt"

type Budget struct {
	CPUThreads  int64
	MemoryMiB   int64
	GPUSessions int64
	IOSlots     int64
}

func (b Budget) Validate() error {
	if b.CPUThreads < 0 ||
		b.MemoryMiB < 0 ||
		b.GPUSessions < 0 ||
		b.IOSlots < 0 {
		return fmt.Errorf(
			"negative resource budget: %+v", b,
		)
	}

	return nil
}

func (b Budget) Fits(limit Budget) bool {
	return b.CPUThreads <= limit.CPUThreads &&
		b.MemoryMiB <= limit.MemoryMiB &&
		b.GPUSessions <= limit.GPUSessions &&
		b.IOSlots <= limit.IOSlots
}

func (b Budget) add(v Budget) Budget {
	return Budget{
		b.CPUThreads + v.CPUThreads,
		b.MemoryMiB + v.MemoryMiB,
		b.GPUSessions + v.GPUSessions,
		b.IOSlots + v.IOSlots,
	}
}

func (b Budget) sub(v Budget) Budget {
	return Budget{
		b.CPUThreads - v.CPUThreads,
		b.MemoryMiB - v.MemoryMiB,
		b.GPUSessions - v.GPUSessions,
		b.IOSlots - v.IOSlots,
	}
}
