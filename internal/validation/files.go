package validation

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func ReadFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() <= 0 ||
		info.Size() > limit {
		return nil, fmt.Errorf(
			"invalid file size or type: %s", path,
		)
	}

	f, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer f.Close()

	data, err := io.ReadAll(
		io.LimitReader(f, limit+1),
	)

	if err != nil {
		return nil, err
	}

	if int64(len(data)) > limit {
		return nil, fmt.Errorf(
			"file too large: %s", path,
		)
	}

	return data, nil
}

func CheckTree(
	ctx context.Context,
	root string,
) (int64, error) {
	var total int64

	err := filepath.WalkDir(
		root,
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if err := ctx.Err(); err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}

			info, err := d.Info()

			if err != nil {
				return err
			}

			if !info.Mode().IsRegular() ||
				info.Size() <= 0 {
				return fmt.Errorf(
					"invalid artifact: %s", path,
				)
			}

			if info.Size() > int64(^uint64(0)>>1)-total {
				return fmt.Errorf("artifact size overflow")
			}

			total += info.Size()

			return nil
		},
	)

	return total, err
}
