package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chi2l3s/vectra/internal/pipeline"
	"github.com/chi2l3s/vectra/internal/resources"
)

func testScheduler(
	t *testing.T,
	cpu int64,
	parallel int,
) *Scheduler {
	t.Helper()

	p, err := resources.NewPool(
		resources.Budget{CPUThreads: cpu},
		parallel,
	)

	if err != nil {
		t.Fatal(err)
	}

	s, err := New(p)

	if err != nil {
		t.Fatal(err)
	}

	return s
}

func graph(
	t *testing.T,
	tasks ...pipeline.Task,
) *pipeline.Graph {
	t.Helper()

	g, err := pipeline.NewGraph(tasks...)

	if err != nil {
		t.Fatal(err)
	}

	return g
}

func TestParallelDependencies(t *testing.T) {
	s := testScheduler(t, 2, 2)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	started := make(chan string, 2)
	gate := make(chan struct{})

	task := func(id string) pipeline.Task {
		return pipeline.Task{
			ID: id,

			Resources: resources.Budget{
				CPUThreads: 1,
			},

			Run: func(ctx context.Context) error {
				started <- id

				select {
				case <-gate:
					return nil

				case <-ctx.Done():
					return ctx.Err()
				}
			},
		}
	}

	joined := make(chan struct{})

	g := graph(t,
		task("a"),
		task("b"),

		pipeline.Task{
			ID:        "join",
			DependsOn: []string{"a", "b"},

			Run: func(context.Context) error {
				close(joined)
				return nil
			},
		},
	)

	done := make(chan error, 1)

	go func() {
		r, err := s.Run(ctx, g)

		if err == nil &&
			r.Tasks["join"].Status != Succeeded {
			err = errors.New("join not successful")
		}

		done <- err
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("tasks not parallel")
		}
	}

	select {
	case <-joined:
		t.Fatal("join ran too early")
	default:
	}

	close(gate)

	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestFailFast(t *testing.T) {
	s := testScheduler(t, 2, 2)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	boom := errors.New("boom")
	started := make(chan struct{})

	g := graph(t,
		pipeline.Task{
			ID: "bad",

			Run: func(ctx context.Context) error {
				select {
				case <-started:
					return boom
				case <-ctx.Done():
					return ctx.Err()
				}
			},
		},

		pipeline.Task{
			ID: "peer",

			Run: func(ctx context.Context) error {
				close(started)
				<-ctx.Done()

				return ctx.Err()
			},
		},

		pipeline.Task{
			ID:        "next",
			DependsOn: []string{"bad"},

			Run: func(context.Context) error {
				return nil
			},
		},
	)

	r, err := s.Run(ctx, g)

	if !errors.Is(err, boom) ||
		r.Tasks["bad"].Status != Failed ||
		r.Tasks["peer"].Status != Canceled ||
		r.Tasks["next"].Status != Skipped {
		t.Fatalf("result=%+v err=%v", r, err)
	}
}

func TestSharedBudget(t *testing.T) {
	s := testScheduler(t, 1, 2)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	entered := make(chan struct{}, 2)
	gate := make(chan struct{})

	g := graph(t, pipeline.Task{
		ID: "work",

		Resources: resources.Budget{
			CPUThreads: 1,
		},

		Run: func(ctx context.Context) error {
			entered <- struct{}{}

			select {
			case <-gate:
				return nil

			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})

	done := make(chan error, 2)

	go func() {
		_, err := s.Run(ctx, g)
		done <- err
	}()

	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	waiting, cancelWaiting := context.WithTimeout(
		ctx,
		40*time.Millisecond,
	)
	defer cancelWaiting()

	r, err := s.Run(waiting, g)

	if !errors.Is(err, context.DeadlineExceeded) ||
		r.Tasks["work"].Status != Skipped {
		t.Fatalf("result=%+v err=%v", r, err)
	}

	go func() {
		_, err := s.Run(ctx, g)
		done <- err
	}()

	close(gate)

	for i := 0; i < 2; i++ {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}

		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}

	select {
	case <-entered:
	default:
		t.Fatal("second run never executed")
	}
}

func TestPanicAndReuse(t *testing.T) {
	s := testScheduler(t, 1, 1)

	g := graph(t, pipeline.Task{
		ID: "panic",

		Resources: resources.Budget{
			CPUThreads: 1,
		},

		Run: func(context.Context) error {
			panic("broken")
		},
	})

	r, err := s.Run(context.Background(), g)

	if err == nil ||
		r.Tasks["panic"].Status != Failed {
		t.Fatalf("result=%+v err=%v", r, err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)
	defer cancel()

	g = graph(t, pipeline.Task{
		ID: "ok",

		Resources: resources.Budget{
			CPUThreads: 1,
		},

		Run: func(context.Context) error {
			return nil
		},
	})

	if _, err := s.Run(ctx, g); err != nil {
		t.Fatal(err)
	}
}

func TestImpossibleDemand(t *testing.T) {
	s := testScheduler(t, 1, 1)

	g := graph(t, pipeline.Task{
		ID: "too-big",

		Resources: resources.Budget{
			CPUThreads: 2,
		},

		Run: func(context.Context) error {
			return nil
		},
	})

	if _, err := s.Run(
		context.Background(),
		g,
	); err == nil {
		t.Fatal("expected capacity error")
	}
}
