package thumbnails

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
)

type atlasWriter struct {
	dir     string
	l       layout
	frame   []byte
	used    int
	count   int
	atlases int
	atlas   *image.RGBA
	err     error
}

func newAtlasWriter(
	dir string,
	l layout,
) *atlasWriter {
	return &atlasWriter{
		dir: dir,
		l:   l,

		frame: make(
			[]byte,
			l.width*l.height*3,
		),
	}
}

func (w *atlasWriter) Write(
	p []byte,
) (int, error) {
	if w.err != nil {
		return 0, w.err
	}

	n := 0

	for len(p) > 0 {
		if w.count >= w.l.count {
			w.err = fmt.Errorf(
				"unexpected extra thumbnail data",
			)

			return n, w.err
		}

		k := copy(w.frame[w.used:], p)

		w.used += k
		n += k
		p = p[k:]

		if w.used == len(w.frame) {
			if err := w.addFrame(); err != nil {
				w.err = err
				return n, err
			}

			w.used = 0
		}
	}

	return n, nil
}

func (w *atlasWriter) addFrame() error {
	l := w.l

	if w.atlas == nil {
		w.atlas = image.NewRGBA(
			image.Rect(
				0,
				0,
				l.width*l.columns,
				l.height*l.rows,
			),
		)
	}

	slot := w.count % l.capacity()

	x := (slot % l.columns) * l.width
	y := (slot / l.columns) * l.height

	for row := 0; row < l.height; row++ {
		src := row * l.width * 3

		dst := w.atlas.PixOffset(
			x,
			y+row,
		)

		for col := 0; col < l.width; col++ {
			w.atlas.Pix[dst] = w.frame[src]
			w.atlas.Pix[dst+1] = w.frame[src+1]
			w.atlas.Pix[dst+2] = w.frame[src+2]
			w.atlas.Pix[dst+3] = 255

			src += 3
			dst += 4
		}
	}

	w.count++

	if w.count%l.capacity() == 0 {
		return w.flush(l.rows)
	}

	return nil
}

func atlasName(index int) string {
	return fmt.Sprintf(
		"sprite-%04d.jpg",
		index,
	)
}

func (w *atlasWriter) flush(rows int) error {
	path := filepath.Join(
		w.dir,
		atlasName(w.atlases+1),
	)

	f, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		return err
	}

	img := w.atlas.SubImage(
		image.Rect(
			0,
			0,
			w.l.width*w.l.columns,
			w.l.height*rows,
		),
	)

	err = errors.Join(
		jpeg.Encode(
			f,
			img,
			&jpeg.Options{
				Quality: w.l.quality,
			},
		),
		f.Close(),
	)

	if err != nil {
		return err
	}

	w.atlases++
	w.atlas = nil

	return nil
}

func (w *atlasWriter) finish() error {
	if w.err != nil {
		return w.err
	}

	if w.used != 0 ||
		w.count == 0 ||
		w.count < w.l.count-1 {
		return fmt.Errorf(
			"incomplete thumbnails: got %d, expected %d",
			w.count,
			w.l.count,
		)
	}

	if rest := w.count % w.l.capacity(); rest != 0 {
		return w.flush(
			1 + (rest-1)/w.l.columns,
		)
	}

	return nil
}
