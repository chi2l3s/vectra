package thumbnails

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/chi2l3s/vectra/internal/validation"
)

func Validate(
	ctx context.Context,
	r Request,
) (Result, error) {
	l, err := buildLayout(r)

	if err != nil {
		return Result{}, err
	}

	index := filepath.Join(
		r.Directory,
		IndexName,
	)

	data, err := validation.ReadFile(
		index,
		16<<20,
	)

	if err != nil {
		return Result{}, err
	}

	count := bytes.Count(
		data,
		[]byte(" --> "),
	)

	if count < 1 ||
		count > l.count ||
		count < l.count-1 {
		return Result{}, fmt.Errorf(
			"unexpected cue count: %d",
			count,
		)
	}

	var expected bytes.Buffer

	if err := writeCues(
		&expected,
		l,
		count,
	); err != nil {
		return Result{}, err
	}

	if !bytes.Equal(data, expected.Bytes()) {
		return Result{}, fmt.Errorf(
			"invalid thumbnail index",
		)
	}

	atlases := 1 + (count-1)/l.capacity()

	for i := 0; i < atlases; i++ {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}

		frames := min(
			l.capacity(),
			count-i*l.capacity(),
		)

		rows := 1 + (frames-1)/l.columns

		path := filepath.Join(
			r.Directory,
			atlasName(i+1),
		)

		raw, err := validation.ReadFile(
			path,
			32<<20,
		)

		if err != nil {
			return Result{}, err
		}

		config, err := jpeg.DecodeConfig(
			bytes.NewReader(raw),
		)

		if err != nil {
			return Result{}, err
		}

		if config.Width != l.width*l.columns ||
			config.Height != l.height*rows {
			return Result{}, fmt.Errorf(
				"invalid atlas dimensions: %s",
				path,
			)
		}

		if _, err := jpeg.Decode(
			bytes.NewReader(raw),
		); err != nil {
			return Result{}, fmt.Errorf(
				"invalid atlas %s: %w",
				path, err,
			)
		}
	}

	entries, err := os.ReadDir(r.Directory)

	if err != nil {
		return Result{}, err
	}

	if len(entries) != atlases+1 {
		return Result{}, fmt.Errorf(
			"unexpected thumbnail artifacts",
		)
	}

	return Result{
		Directory:  r.Directory,
		Index:      index,
		Width:      l.width,
		Height:     l.height,
		FrameCount: count,
		AtlasCount: atlases,
	}, nil
}
