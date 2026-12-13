package packaging

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var renditionID = regexp.MustCompile(
	`^[a-z0-9_-]{1,128}$`,
)

var languageTag = regexp.MustCompile(
	`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`,
)

type descriptor struct {
	folder string
	arg    string
}

func buildDescriptors(
	r Request,
) ([]descriptor, error) {
	if len(r.Artifacts.Video) == 0 {
		return nil, fmt.Errorf(
			"no video artifacts",
		)
	}

	var result []descriptor

	seen := map[string]bool{}

	add := func(
		path, kind, folder, extra string,
	) error {
		if seen[folder] {
			return fmt.Errorf(
				"duplicate track %q", folder,
			)
		}

		if strings.TrimSpace(path) == "" {
			return fmt.Errorf(
				"empty input path",
			)
		}

		path, err := filepath.Abs(path)

		if err != nil {
			return err
		}

		path = filepath.ToSlash(path)

		if strings.ContainsAny(path, ",=\r\n") {
			return fmt.Errorf(
				"unsupported descriptor path %q",
				path,
			)
		}

		if err := nonemptyFile(path); err != nil {
			return err
		}

		arg := fmt.Sprintf(
			"in=%s,stream=%s,"+
				"init_segment=%s/init.mp4,"+
				"segment_template=%s/segment-$Number$.m4s",
			path,
			kind,
			folder,
			folder,
		)

		seen[folder] = true

		result = append(result, descriptor{
			folder: folder,
			arg:    arg + extra,
		})

		return nil
	}

	for _, v := range r.Artifacts.Video {
		if !renditionID.MatchString(
			v.Rendition.ID,
		) {
			return nil, fmt.Errorf(
				"invalid rendition ID %q",
				v.Rendition.ID,
			)
		}

		err := add(
			v.Path,
			"video",
			"video/"+v.Rendition.ID,
			"",
		)

		if err != nil {
			return nil, err
		}
	}

	main := 0

	for i, a := range r.Artifacts.Audio {
		if a.Rendition.Default {
			main = i
			break
		}
	}

	for i, a := range r.Artifacts.Audio {
		if a.Rendition.SourceIndex < 0 {
			return nil, fmt.Errorf(
				"invalid audio index",
			)
		}

		lang := strings.ToLower(
			strings.TrimSpace(a.Rendition.Language),
		)

		role := "alternate"

		if i == main {
			role = "main"
		}

		id := fmt.Sprintf(
			"audio-%d",
			a.Rendition.SourceIndex,
		)

		extra := ""

		if lang != "und" && languageTag.MatchString(lang) {
			extra += ",language=" + lang
		}

		extra += ",dash_roles=" + role +
			",dash_label=" + id

		err := add(
			a.Path,
			"audio",
			"audio/"+id,
			extra,
		)

		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

func nonemptyFile(path string) error {
	info, err := os.Stat(path)

	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() ||
		info.Size() == 0 {
		return fmt.Errorf(
			"not a nonempty file: %s",
			path,
		)
	}

	return nil
}
