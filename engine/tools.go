package engine

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/chi2l3s/vectra/internal/process"
)

type ToolStatus struct {
	Name    string
	Path    string
	Version string
	Err     error
}

type toolSpec struct {
	name string
	path string
	flag string
}

func toolSpecs(o Options) []toolSpec {
	return []toolSpec{
		{"ffmpeg", o.FFmpegPath, "-version"},
		{"ffprobe", o.FFprobePath, "-version"},
		{"packager", o.PackagerPath, "--version"},
	}
}

func resolveTool(t toolSpec) (string, error) {
	path := t.path

	if path == "" {
		path = t.name
	}

	found, err := exec.LookPath(path)

	if err != nil {
		return "", fmt.Errorf(
			"find %s: %w", t.name, err,
		)
	}

	return filepath.Abs(found)
}

func CheckTools(
	ctx context.Context,
	o Options,
) []ToolStatus {
	var result []ToolStatus

	for _, t := range toolSpecs(o) {
		s := ToolStatus{Name: t.name}

		s.Path, s.Err = resolveTool(t)

		if s.Err == nil {
			var out bytes.Buffer

			r, err := (process.ExecRunner{}).Run(
				ctx,
				process.Command{
					Name:   s.Path,
					Args:   []string{t.flag},
					Stdout: &out,
				},
			)

			if err != nil {
				s.Err = fmt.Errorf(
					"%w; stderr: %s",
					err,
					r.StderrTail,
				)
			} else {
				version := strings.TrimSpace(
					out.String(),
				)

				if version == "" {
					version = strings.TrimSpace(
						r.StderrTail,
					)
				}

				s.Version, _, _ = strings.Cut(
					version, "\n",
				)

				s.Version = strings.TrimSpace(
					s.Version,
				)
			}
		}

		result = append(result, s)
	}

	return result
}
