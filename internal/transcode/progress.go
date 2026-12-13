package transcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	Frame   int64
	Encoded time.Duration
	Speed   float64
	End     bool
}

type progressWriter struct {
	line    []byte
	current Progress
	notify  func(Progress)
}

func (w *progressWriter) Write(
	p []byte,
) (n int, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf(
				"progress callback panic: %v", v,
			)
		}
	}()

	for _, b := range p {
		if b == '\n' {
			w.parse(
				strings.TrimSpace(string(w.line)),
			)

			w.line = w.line[:0]
		} else {
			if len(w.line) >= 4096 {
				return n, fmt.Errorf(
					"FFmpeg progress line too long",
				)
			}

			w.line = append(w.line, b)
		}

		n++
	}

	return n, nil
}

func (w *progressWriter) parse(line string) {
	key, value, ok := strings.Cut(line, "=")

	if !ok {
		return
	}

	value = strings.TrimSpace(value)

	switch key {
	case "frame":
		if v, err := strconv.ParseInt(
			value, 10, 64,
		); err == nil && v >= 0 {
			w.current.Frame = v
		}

	case "out_time_us":
		if v, err := strconv.ParseInt(
			value, 10, 64,
		); err == nil &&
			v >= 0 &&
			v <= math.MaxInt64/int64(time.Microsecond) {

			w.current.Encoded =
				time.Duration(v) * time.Microsecond
		}

	case "speed":
		if v, err := strconv.ParseFloat(
			strings.TrimSuffix(value, "x"), 64,
		); err == nil &&
			v >= 0 &&
			!math.IsInf(v, 0) {

			w.current.Speed = v
		}

	case "progress":
		if value == "continue" || value == "end" {
			w.current.End = value == "end"

			if w.notify != nil {
				w.notify(w.current)
			}

			w.current = Progress{}
		}
	}
}
