package artifacts

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/thumbnails"
	"github.com/chi2l3s/vectra/plan"
)

func put(t *testing.T, path string, data []byte) {
	t.Helper()

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T, w *Workspace) plan.Plan {
	t.Helper()

	const id = "h264-640x360"

	folder := filepath.Join(
		w.Media(),
		"video",
		id,
	)

	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}

	box := func(name string) []byte {
		return append(
			[]byte{0, 0, 0, 9},
			append([]byte(name), 1)...,
		)
	}

	put(
		t,
		filepath.Join(folder, "init.mp4"),
		append(box("ftyp"), box("moov")...),
	)

	put(
		t,
		filepath.Join(folder, "segment-1.m4s"),
		append(box("moof"), box("mdat")...),
	)

	mpd := fmt.Sprintf(
		`<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" type="static">
			<Period>
				<AdaptationSet width="640" height="360">
					<Representation bandwidth="650000" codecs="avc1.64001f">
						<SegmentTemplate timescale="1000"
							initialization="video/%s/init.mp4"
							media="video/%s/segment-$Number$.m4s">
							<SegmentTimeline>
								<S t="0" d="4000"/>
							</SegmentTimeline>
						</SegmentTemplate>
					</Representation>
				</AdaptationSet>
			</Period>
		</MPD>`,
		id,
		id,
	)

	put(
		t,
		filepath.Join(w.Media(), "manifest.mpd"),
		[]byte(mpd),
	)

	put(
		t,
		filepath.Join(
			w.Thumbnails(),
			"thumbnails.vtt",
		),

		[]byte(
			"WEBVTT\n\n"+
				"00:00:00.000 --> 00:00:04.000\n"+
				"sprite-0001.jpg#xywh=0,0,160,90\n\n",
		),
	)

	f, err := os.Create(
		filepath.Join(
			w.Thumbnails(),
			"sprite-0001.jpg",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(
		image.Rect(0, 0, 800, 90),
	)

	if err := jpeg.Encode(f, img, nil); err != nil {
		f.Close()
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	return plan.Plan{
		Duration:        4 * time.Second,
		SegmentDuration: 4 * time.Second,

		Video: plan.VideoPlan{
			Renditions: []plan.VideoRendition{
				{
					ID:     id,
					Width:  640,
					Height: 360,
					Codec:  "h264",
				},
			},
		},
	}
}

func TestFinalize(t *testing.T) {
	for _, mode := range []string{
		"success",
		"missing-segment",
		"bad-index",
		"canceled",
	} {
		t.Run(mode, func(t *testing.T) {
			dest := filepath.Join(
				t.TempDir(),
				"movie",
			)

			w, err := NewWorkspace(dest)

			if err != nil {
				t.Fatal(err)
			}

			defer w.Close()

			if other, err := NewWorkspace(dest); err == nil {
				other.Close()
				t.Fatal("destination not locked")
			}

			p := fixture(t, w)

			put(
				t,
				filepath.Join(
					w.Encoded(),
					"temp.mp4",
				),
				[]byte("temporary"),
			)

			ctx, cancel := context.WithCancel(
				context.Background(),
			)

			defer cancel()

			switch mode {
			case "missing-segment":
				err := os.Remove(
					filepath.Join(
						w.Media(),
						"video",
						"h264-640x360",
						"segment-1.m4s",
					),
				)

				if err != nil {
					t.Fatal(err)
				}

			case "bad-index":
				put(
					t,
					filepath.Join(
						w.Thumbnails(),
						"thumbnails.vtt",
					),
					[]byte("invalid"),
				)

			case "canceled":
				cancel()
			}

			r, err := Finalize(
				ctx,
				w,
				p,
				thumbnails.DefaultOptions(),
			)

			if mode == "success" {
				if err != nil {
					t.Fatal(err)
				}

				if _, err := os.Stat(r.Metadata); err != nil {
					t.Fatal(err)
				}

				_, err := os.Stat(
					filepath.Join(dest, "encoded"),
				)

				if !os.IsNotExist(err) {
					t.Fatal("encoded artifacts published")
				}

			} else {
				if err == nil {
					t.Fatal("invalid package published")
				}

				if _, err := os.Stat(dest); !os.IsNotExist(err) {
					t.Fatal("destination exists")
				}
			}

			root := w.root

			if err := w.Close(); err != nil {
				t.Fatal(err)
			}

			if _, err := os.Stat(root); !os.IsNotExist(err) {
				t.Fatal("workspace leaked")
			}

			if mode == "success" {
				if other, err := NewWorkspace(dest); err == nil {
					other.Close()
					t.Fatal("existing output accepted")
				}
			}
		})
	}
}
