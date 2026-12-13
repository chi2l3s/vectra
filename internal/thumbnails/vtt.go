package thumbnails

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func timestamp(ms int64) string {
	return fmt.Sprintf(
		"%02d:%02d:%02d.%03d",
		ms/3600000,
		ms/60000%60,
		ms/1000%60,
		ms%1000,
	)
}

func writeCues(
	out io.Writer,
	l layout,
	count int,
) error {
	if _, err := io.WriteString(
		out,
		"WEBVTT\n\n",
	); err != nil {
		return err
	}

	for i := 0; i < count; i++ {
		start := int64(i) * l.intervalMS
		end := start + l.intervalMS

		if i == count-1 {
			end = l.durationMS
		}

		slot := i % l.capacity()

		x := slot % l.columns * l.width
		y := slot / l.columns * l.height

		_, err := fmt.Fprintf(
			out,
			"%s --> %s\n%s#xywh=%d,%d,%d,%d\n\n",
			timestamp(start),
			timestamp(end),
			atlasName(i/l.capacity()+1),
			x,
			y,
			l.width,
			l.height,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func writeIndex(
	dir string,
	l layout,
	count int,
) error {
	f, err := os.OpenFile(
		filepath.Join(dir, IndexName),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		return err
	}

	w := bufio.NewWriter(f)

	return errors.Join(
		writeCues(w, l, count),
		w.Flush(),
		f.Close(),
	)
}
