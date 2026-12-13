package packaging

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chi2l3s/vectra/internal/process"
)

type Shaka struct {
	runner process.Runner
	binary string
}

var _ Packager = (*Shaka)(nil)

func NewShaka(
	runner process.Runner,
	binary string,
) *Shaka {
	if binary == "" {
		binary = "packager"
	}

	return &Shaka{
		runner: runner,
		binary: binary,
	}
}

func (s *Shaka) Package(
	ctx context.Context,
	r Request,
) (Result, error) {
	if s.runner == nil ||
		strings.TrimSpace(r.Directory) == "" ||
		r.SegmentDuration <= 0 {
		return Result{}, fmt.Errorf(
			"invalid packaging request or runner",
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	descriptors, err := buildDescriptors(r)

	if err != nil {
		return Result{}, err
	}

	dir, err := filepath.Abs(r.Directory)

	if err != nil {
		return Result{}, err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return Result{}, err
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return Result{}, err
	}

	if len(entries) != 0 {
		return Result{}, fmt.Errorf(
			"packaging directory must be empty",
		)
	}

	args := make(
		[]string,
		0,
		len(descriptors)+7,
	)

	for _, d := range descriptors {
		err := os.MkdirAll(
			filepath.Join(dir, d.folder),
			0755,
		)

		if err != nil {
			return Result{}, err
		}

		args = append(args, d.arg)
	}

	seconds := strconv.FormatFloat(
		r.SegmentDuration.Seconds(),
		'f',
		9,
		64,
	)

	args = append(
		args,
		"--segment_duration", seconds,
		"--fragment_duration", seconds,

		"--allow_approximate_segment_timeline=false",
		"--segment_template_constant_duration=false",

		"--generate_static_live_mpd",
		"--mpd_output", ManifestName,
	)

	result, err := s.runner.Run(
		ctx,
		process.Command{
			Name: s.binary,
			Args: args,
			Dir:  dir,
		},
	)

	if err != nil {
		return Result{}, fmt.Errorf(
			"shaka packager: %w; stderr: %s",
			err,
			result.StderrTail,
		)
	}

	manifest := filepath.Join(
		dir,
		ManifestName,
	)

	if err := checkManifest(manifest); err != nil {
		return Result{}, err
	}

	for _, d := range descriptors {
		for _, name := range []string{
			"init.mp4",
			"segment-1.m4s",
		} {
			path := filepath.Join(
				dir, d.folder, name,
			)

			if err := nonemptyFile(path); err != nil {
				return Result{}, fmt.Errorf(
					"incomplete package: %w",
					err,
				)
			}
		}
	}

	return Result{
		Directory: dir,
		Manifest:  manifest,
	}, nil
}

func checkManifest(path string) error {
	data, err := os.ReadFile(path)

	if err != nil {
		return err
	}

	var mpd struct {
		XMLName xml.Name
		Type    string     `xml:"type,attr"`
		Periods []struct{} `xml:"Period"`
	}

	if err := xml.Unmarshal(data, &mpd); err != nil {
		return fmt.Errorf(
			"invalid MPD: %w", err,
		)
	}

	if mpd.XMLName.Local != "MPD" ||
		mpd.XMLName.Space != "urn:mpeg:dash:schema:mpd:2011" ||
		mpd.Type != "static" ||
		len(mpd.Periods) == 0 {
		return fmt.Errorf(
			"expected static DASH MPD with a period",
		)
	}

	return nil
}
