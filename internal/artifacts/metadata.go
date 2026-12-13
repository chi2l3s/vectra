package artifacts

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/chi2l3s/vectra/internal/validation"
)

const MetadataName = "metadata.json"

type ThumbnailMetadata struct {
	Index   string `json:"index"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Frames  int    `json:"frames"`
	Atlases int    `json:"atlases"`
}

type Metadata struct {
	Version           int                `json:"version"`
	Manifest          string             `json:"manifest"`
	DurationMS        int64              `json:"source_duration_ms"`
	SegmentDurationMS int64              `json:"target_segment_duration_ms"`
	MediaBytes        int64              `json:"media_bytes"`
	Tracks            []validation.Track `json:"tracks"`
	Thumbnails        ThumbnailMetadata  `json:"thumbnails"`
}

func writeMetadata(dir string, m Metadata) error {
	f, err := os.OpenFile(
		filepath.Join(dir, MetadataName),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		return err
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")

	return errors.Join(
		enc.Encode(m),
		f.Close(),
	)
}
