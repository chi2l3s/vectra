package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chi2l3s/vectra/internal/process"
	"github.com/chi2l3s/vectra/media"
)

const maxProbeOutput = 8 * 1024 * 1024

var errOutputLimit = errors.New(
	"ffprobe output exceeds limit",
)

type limitedBuffer struct {
	buffer bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > maxProbeOutput-b.buffer.Len() {
		return 0, errOutputLimit
	}

	return b.buffer.Write(p)
}

type FFprobe struct {
	runner process.Runner
	binary string
}

var _ Prober = (*FFprobe)(nil)

func NewFFprobe(
	runner process.Runner,
	binary string,
) *FFprobe {
	if binary == "" {
		binary = "ffprobe"
	}

	return &FFprobe{
		runner: runner,
		binary: binary,
	}
}

func (p *FFprobe) Probe(
	ctx context.Context,
	path string,
) (media.Metadata, error) {
	if strings.TrimSpace(path) == "" {
		return media.Metadata{}, errors.New("media path is required")
	}

	if p.runner == nil {
		return media.Metadata{}, errors.New("process runner is required")
	}

	absolute, err := filepath.Abs(path)

	if err != nil {
		return media.Metadata{}, fmt.Errorf("resolve media path: %w", err)
	}

	var output limitedBuffer

	result, err := p.runner.Run(
		ctx,
		process.Command{
			Name: p.binary,
			Args: []string{
				"-v", "error",
				"-protocol_whitelist", "file",
				"-show_format",
				"-show_streams",
				"-of", "json",
				"-i", absolute,
			},
			Stdout: &output,
		},
	)

	if err != nil {
		return media.Metadata{}, fmt.Errorf(
			"ffprobe: %w; stderr: %s",
			err,
			result.StderrTail,
		)
	}

	var doc probeDocument

	if err := json.Unmarshal(
		output.buffer.Bytes(),
		&doc,
	); err != nil {
		return media.Metadata{}, fmt.Errorf("decode ffprobe JSON: %w", err)
	}

	if len(doc.Streams) == 0 {
		return media.Metadata{}, errors.New("no media streams found")
	}

	return normalize(doc), nil
}
