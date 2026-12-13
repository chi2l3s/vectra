package artifacts

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/internal/validation"
	"github.com/chi2l3s/vectra/plan"
)

type Result struct {
	Directory      string
	Manifest       string
	Metadata       string
	ThumbnailIndex string
}

func Finalize(
	ctx context.Context,
	w *Workspace,
	p plan.Plan,
	opt thumbnails.Options,
) (Result, error) {
	if w == nil ||
		w.closed ||
		w.published ||
		w.root == "" {
		return Result{}, fmt.Errorf(
			"workspace unavailable",
		)
	}

	size, err := validation.CheckTree(
		ctx,
		w.Package(),
	)

	if err != nil {
		return Result{}, err
	}

	tracks, err := validation.DASH(
		ctx,
		w.Media(),
		p,
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"validate DASH: %w", err,
		)
	}

	sprites, err := thumbnails.Validate(
		ctx,

		thumbnails.Request{
			Directory: w.Thumbnails(),
			Plan:      p,
			Options:   opt,
		},
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"validate thumbnails: %w", err,
		)
	}

	m := Metadata{
		Version:  1,
		Manifest: "media/manifest.mpd",

		DurationMS: int64(
			p.Duration / time.Millisecond,
		),

		SegmentDurationMS: int64(
			p.SegmentDuration / time.Millisecond,
		),

		MediaBytes: size,
		Tracks:     tracks,

		Thumbnails: ThumbnailMetadata{
			Index:   "thumbnails/thumbnails.vtt",
			Width:   sprites.Width,
			Height:  sprites.Height,
			Frames:  sprites.FrameCount,
			Atlases: sprites.AtlasCount,
		},
	}

	if err := writeMetadata(w.Package(), m); err != nil {
		return Result{}, err
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	if err := w.publish(); err != nil {
		return Result{}, err
	}

	dir := w.Destination()

	return Result{
		Directory: dir,

		Manifest: filepath.Join(
			dir,
			"media",
			"manifest.mpd",
		),

		Metadata: filepath.Join(
			dir,
			MetadataName,
		),

		ThumbnailIndex: filepath.Join(
			dir,
			"thumbnails",
			"thumbnails.vtt",
		),
	}, nil
}
