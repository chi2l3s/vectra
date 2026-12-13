package media

import "time"

type Metadata struct {
	Format     string
	Duration   time.Duration
	StartTime  *time.Duration
	SizeBytes  int64
	BitrateBps int64
	Streams    []Stream
}

func (m Metadata) PrimaryVideo() (Stream, bool) {
	var first Stream
	found := false

	for _, s := range m.Streams {
		if s.Kind != StreamVideo ||
			s.AttachedPicture ||
			s.Video == nil ||
			s.Video.Width <= 0 ||
			s.Video.Height <= 0 {
			continue
		}

		if s.Default {
			return s, true
		}

		if !found {
			first = s
			found = true
		}
	}

	return first, found
}
