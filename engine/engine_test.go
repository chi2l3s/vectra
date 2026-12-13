package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/resources"
	"github.com/chi2l3s/vectra/media"
)

func TestOptions(t *testing.T) {
	o, err := normalizeOptions(
		Options{CPUThreads: 3},
	)

	if err != nil ||
		o.GroupSize != 1 ||
		o.VideoThreads != 3 {
		t.Fatalf("options=%+v err=%v", o, err)
	}

	for _, bad := range []Options{
		{CPUThreads: 2},
		{MemoryMiB: 1024},
		{CPUThreads: 4, VideoThreads: 5},
		{CPUThreads: 4, GroupSize: 3},
		{MaxJobs: -1},
	} {
		if _, err := normalizeOptions(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

type probeFunc func(
	context.Context,
	string,
) (media.Metadata, error)

func (f probeFunc) Probe(
	ctx context.Context,
	s string,
) (media.Metadata, error) {
	return f(ctx, s)
}

func testEngine(t *testing.T) *Engine {
	t.Helper()

	o, err := normalizeOptions(
		Options{
			CPUThreads: 4,
			MaxJobs:    1,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	e, err := newEngine(o)

	if err != nil {
		t.Fatal(err)
	}

	return e
}

func testRequest(t *testing.T) Request {
	t.Helper()

	dir := t.TempDir()

	source := filepath.Join(
		dir,
		"source.mp4",
	)

	if err := os.WriteFile(
		source,
		[]byte("fixture"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	return Request{
		Source:      source,
		Destination: filepath.Join(dir, "movie"),
		Profile:     media.StandardProfile(),
	}
}

func TestProbeFailureCleanup(t *testing.T) {
	e := testEngine(t)

	boom := errors.New("probe failed")

	e.prober = probeFunc(func(
		context.Context,
		string,
	) (media.Metadata, error) {
		return media.Metadata{}, boom
	})

	r := testRequest(t)

	var last Event

	r.OnEvent = func(e Event) {
		last = e
	}

	for i := 0; i < 2; i++ {
		_, err := e.Process(
			context.Background(),
			r,
		)

		if !errors.Is(err, boom) ||
			last.Kind != EventFailed {
			t.Fatalf(
				"event=%+v err=%v",
				last, err,
			)
		}

		entries, err := os.ReadDir(
			filepath.Dir(r.Destination),
		)

		if err != nil ||
			len(entries) != 1 ||
			entries[0].Name() != "source.mp4" {
			t.Fatalf(
				"workspace leaked: %v %v",
				entries, err,
			)
		}
	}
}

func TestWaitingCancellation(t *testing.T) {
	e := testEngine(t)
	r := testRequest(t)

	e.jobs <- struct{}{}

	defer func() {
		<-e.jobs
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Millisecond,
	)

	defer cancel()

	_, err := e.Process(ctx, r)

	if !errors.Is(
		err,
		context.DeadlineExceeded,
	) {
		t.Fatal(err)
	}

	if _, err := os.Stat(
		r.Destination + ".vectra-lock",
	); !os.IsNotExist(err) {
		t.Fatal("created workspace while waiting")
	}
}

func TestResourceCancellation(t *testing.T) {
	e := testEngine(t)

	release, ok, err := e.pool.TryAcquire(
		resources.Budget{
			CPUThreads: 4,
		},
	)

	if err != nil || !ok {
		t.Fatalf("acquire: %v %v", ok, err)
	}

	defer release()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Millisecond,
	)

	defer cancel()

	err = e.withResources(
		ctx,

		resources.Budget{
			CPUThreads: 1,
		},

		func() error {
			return errors.New(
				"unexpected execution",
			)
		},
	)

	if !errors.Is(
		err,
		context.DeadlineExceeded,
	) {
		t.Fatal(err)
	}
}

func TestEvents(t *testing.T) {
	n := 0

	emit := eventEmitter(func(Event) {
		n++
	})

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			emit(Event{
				Kind: EventProgress,
			})
		}()
	}

	wg.Wait()

	if n != 50 {
		t.Fatalf("events=%d", n)
	}
}

func TestEngineReal(t *testing.T) {
	source := os.Getenv(
		"VECTRA_TEST_DASH_SOURCE",
	)

	if source == "" {
		t.Skip("VECTRA_TEST_DASH_SOURCE not set")
	}

	e, err := New(Options{
		CPUThreads: 8,
	})

	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)

	defer cancel()

	var last Event

	r, err := e.Process(
		ctx,

		Request{
			Source: source,

			Destination: filepath.Join(
				t.TempDir(),
				"movie",
			),

			Profile: media.StandardProfile(),

			OnEvent: func(e Event) {
				last = e
			},
		},
	)

	if err != nil ||
		last.Kind != EventDone {
		t.Fatalf(
			"result=%+v event=%+v err=%v",
			r, last, err,
		)
	}

	if r.CleanupWarning != "" {
		t.Fatal(r.CleanupWarning)
	}

	for _, p := range []string{
		r.Manifest,
		r.Metadata,
		r.ThumbnailIndex,
	} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
}
