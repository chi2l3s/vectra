package validation

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chi2l3s/vectra/plan"
)

type Track struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Codec     string `json:"codec"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Bandwidth int64  `json:"bandwidth_bps"`
	Segments  int    `json:"segments"`
}

type representation struct {
	Width     int              `xml:"width,attr"`
	Height    int              `xml:"height,attr"`
	Codecs    string           `xml:"codecs,attr"`
	Bandwidth int64            `xml:"bandwidth,attr"`
	Base      []string         `xml:"BaseURL"`
	Template  *segmentTemplate `xml:"SegmentTemplate"`
}

type adaptation struct {
	Width    int              `xml:"width,attr"`
	Height   int              `xml:"height,attr"`
	Codecs   string           `xml:"codecs,attr"`
	Base     []string         `xml:"BaseURL"`
	Template *segmentTemplate `xml:"SegmentTemplate"`
	Reps     []representation `xml:"Representation"`
}

type period struct {
	Base     []string         `xml:"BaseURL"`
	Template *segmentTemplate `xml:"SegmentTemplate"`
	Sets     []adaptation     `xml:"AdaptationSet"`
}

var validID = regexp.MustCompile(
	`^[a-z0-9_-]{1,128}$`,
)

func DASH(
	ctx context.Context,
	dir string,
	p plan.Plan,
) ([]Track, error) {
	data, err := ReadFile(
		filepath.Join(dir, "manifest.mpd"),
		16<<20,
	)

	if err != nil {
		return nil, err
	}

	var mpd struct {
		XMLName xml.Name
		Type    string   `xml:"type,attr"`
		Base    []string `xml:"BaseURL"`
		Periods []period `xml:"Period"`
	}

	if err := xml.Unmarshal(data, &mpd); err != nil {
		return nil, err
	}

	if mpd.XMLName.Local != "MPD" ||
		mpd.XMLName.Space != "urn:mpeg:dash:schema:mpd:2011" ||
		mpd.Type != "static" ||
		len(mpd.Periods) != 1 ||
		len(mpd.Base) != 0 ||
		len(mpd.Periods[0].Base) != 0 {
		return nil, fmt.Errorf(
			"unsupported MPD structure",
		)
	}

	expected := map[string]Track{}

	add := func(t Track) error {
		folder := t.Kind + "/" + t.ID

		if _, ok := expected[folder+"/init.mp4"]; ok {
			return fmt.Errorf(
				"duplicate track %s", folder,
			)
		}

		expected[folder+"/init.mp4"] = t

		return nil
	}

	for _, v := range p.Video.Renditions {
		if !validID.MatchString(v.ID) {
			return nil, fmt.Errorf(
				"invalid rendition ID",
			)
		}

		err := add(Track{
			ID:     v.ID,
			Kind:   "video",
			Width:  v.Width,
			Height: v.Height,
		})

		if err != nil {
			return nil, err
		}
	}

	if len(expected) == 0 {
		return nil, fmt.Errorf("no video tracks")
	}

	for _, a := range p.Audio {
		if a.SourceIndex < 0 {
			return nil, fmt.Errorf(
				"invalid audio index",
			)
		}

		err := add(Track{
			ID: fmt.Sprintf(
				"audio-%d", a.SourceIndex,
			),
			Kind: "audio",
		})

		if err != nil {
			return nil, err
		}
	}

	var tracks []Track
	var reference []span

	total := 0

	for _, a := range mpd.Periods[0].Sets {
		if len(a.Base) != 0 {
			return nil, fmt.Errorf(
				"BaseURL unsupported",
			)
		}

		for _, r := range a.Reps {
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			t := r.Template

			if t == nil {
				t = a.Template
			}

			if t == nil {
				t = mpd.Periods[0].Template
			}

			if t == nil || len(r.Base) != 0 {
				return nil, fmt.Errorf(
					"unsupported representation",
				)
			}

			track, ok := expected[t.Init]

			if !ok {
				return nil, fmt.Errorf(
					"unexpected or duplicate init: %s",
					t.Init,
				)
			}

			folder := track.Kind + "/" + track.ID

			if t.Media != folder+"/segment-$Number$.m4s" ||
				r.Bandwidth <= 0 {
				return nil, fmt.Errorf(
					"invalid template: %s", folder,
				)
			}

			if r.Width == 0 {
				r.Width = a.Width
			}

			if r.Height == 0 {
				r.Height = a.Height
			}

			if r.Codecs == "" {
				r.Codecs = a.Codecs
			}

			if track.Kind == "video" {
				if track.Width != r.Width ||
					track.Height != r.Height ||
					!strings.HasPrefix(r.Codecs, "avc1.") {
					return nil, fmt.Errorf(
						"video metadata mismatch: %s",
						folder,
					)
				}
			} else if !strings.HasPrefix(r.Codecs, "mp4a.") {
				return nil, fmt.Errorf(
					"audio codec mismatch: %s", folder,
				)
			}

			spans, err := expand(*t)

			if err != nil {
				return nil, fmt.Errorf(
					"%s: %w", folder, err,
				)
			}

			total += len(spans)

			if total > 1000000 {
				return nil, fmt.Errorf(
					"too many segments",
				)
			}

			if track.Kind == "video" {
				if reference == nil {
					reference = spans
				} else if !aligned(reference, spans) {
					return nil, fmt.Errorf(
						"unaligned video timeline: %s",
						folder,
					)
				}
			}

			init := filepath.Join(
				dir,
				filepath.FromSlash(t.Init),
			)

			if err := checkMP4(init, true); err != nil {
				return nil, err
			}

			for i := range spans {
				if err := ctx.Err(); err != nil {
					return nil, err
				}

				file := strings.Replace(
					t.Media,
					"$Number$",
					fmt.Sprint(i+1),
					1,
				)

				path := filepath.Join(
					dir,
					filepath.FromSlash(file),
				)

				if err := checkMP4(path, false); err != nil {
					return nil, err
				}
			}

			entries, err := os.ReadDir(
				filepath.Join(
					dir,
					filepath.FromSlash(folder),
				),
			)

			if err != nil {
				return nil, err
			}

			if len(entries) != len(spans)+1 {
				return nil, fmt.Errorf(
					"unexpected files in %s",
					folder,
				)
			}

			track.Codec = r.Codecs
			track.Bandwidth = r.Bandwidth
			track.Segments = len(spans)

			tracks = append(tracks, track)

			delete(expected, t.Init)
		}
	}

	if len(expected) != 0 {
		return nil, fmt.Errorf(
			"missing %d tracks", len(expected),
		)
	}

	return tracks, nil
}
