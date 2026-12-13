package validation

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

func checkMP4(path string, init bool) error {
	info, err := os.Lstat(path)

	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf(
			"not a regular MP4: %s", path,
		)
	}

	f, err := os.Open(path)

	if err != nil {
		return err
	}

	defer f.Close()

	remaining := uint64(info.Size())
	seen := map[string]bool{}

	for remaining > 0 {
		var header [8]byte

		if remaining < 8 {
			return fmt.Errorf(
				"truncated box: %s", path,
			)
		}

		if _, err := io.ReadFull(
			f, header[:],
		); err != nil {
			return err
		}

		size := uint64(
			binary.BigEndian.Uint32(header[:4]),
		)

		kind := string(header[4:])
		head := uint64(8)

		if size == 1 {
			if remaining < 16 {
				return fmt.Errorf(
					"truncated extended box: %s", path,
				)
			}

			if _, err := io.ReadFull(
				f, header[:],
			); err != nil {
				return err
			}

			size = binary.BigEndian.Uint64(header[:])
			head = 16

		} else if size == 0 {
			size = remaining
		}

		if size < head || size > remaining {
			return fmt.Errorf(
				"invalid %s box: %s", kind, path,
			)
		}

		if size > head {
			seen[kind] = true
		}

		if _, err := f.Seek(
			int64(size-head),
			io.SeekCurrent,
		); err != nil {
			return err
		}

		remaining -= size
	}

	if (init && (!seen["ftyp"] || !seen["moov"])) ||
		(!init && (!seen["moof"] || !seen["mdat"])) {
		return fmt.Errorf(
			"missing required MP4 boxes: %s", path,
		)
	}

	return nil
}
