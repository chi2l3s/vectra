package artifacts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Workspace struct {
	root        string
	destination string
	lock        string

	closed    bool
	published bool
	closeErr  error
}

func NewWorkspace(destination string) (*Workspace, error) {
	if strings.TrimSpace(destination) == "" {
		return nil, fmt.Errorf("destination required")
	}

	dest, err := filepath.Abs(destination)
	if err != nil {
		return nil, err
	}

	parent := filepath.Dir(dest)

	if dest == parent {
		return nil, fmt.Errorf("invalid destination root")
	}

	if err := os.MkdirAll(parent, 0755); err != nil {
		return nil, err
	}

	lock := dest + ".vectra-lock"

	if err := os.Mkdir(lock, 0700); err != nil {
		return nil, fmt.Errorf(
			"reserve destination: %w", err,
		)
	}

	fail := func(err error) (*Workspace, error) {
		return nil, errors.Join(err, os.Remove(lock))
	}

	if err := requireAbsent(dest); err != nil {
		return fail(err)
	}

	root, err := os.MkdirTemp(parent, ".vectra-")
	if err != nil {
		return fail(err)
	}

	w := &Workspace{
		root:        root,
		destination: dest,
		lock:        lock,
	}

	for _, dir := range []string{
		w.Encoded(),
		w.Media(),
		w.Thumbnails(),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, errors.Join(err, w.Close())
		}
	}

	return w, nil
}

func (w *Workspace) Encoded() string {
	return filepath.Join(w.root, "encoded")
}

func (w *Workspace) Package() string {
	return filepath.Join(w.root, "package")
}

func (w *Workspace) Media() string {
	return filepath.Join(w.Package(), "media")
}

func (w *Workspace) Thumbnails() string {
	return filepath.Join(w.Package(), "thumbnails")
}

func (w *Workspace) Destination() string {
	return w.destination
}

func requireAbsent(path string) error {
	_, err := os.Lstat(path)

	if err == nil {
		return fmt.Errorf(
			"destination exists: %s", path,
		)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func (w *Workspace) publish() error {
	if w.closed || w.published || w.root == "" {
		return fmt.Errorf("workspace unavailable")
	}

	if err := requireAbsent(w.destination); err != nil {
		return err
	}

	if err := os.Rename(
		w.Package(),
		w.destination,
	); err != nil {
		return err
	}

	w.published = true

	return nil
}

func (w *Workspace) Close() error {
	if w.closed {
		return w.closeErr
	}

	w.closed = true

	if w.root == "" {
		return nil
	}

	w.closeErr = errors.Join(
		os.RemoveAll(w.root),
		os.Remove(w.lock),
	)

	return w.closeErr
}
