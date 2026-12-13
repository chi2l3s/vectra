package resources

import "testing"

func TestPool(t *testing.T) {
	p, err := NewPool(
		Budget{
			CPUThreads: 4,
			MemoryMiB:  1024,
		},
		2,
	)

	if err != nil {
		t.Fatal(err)
	}

	if p.Check(Budget{GPUSessions: 1}) == nil ||
		p.Check(Budget{CPUThreads: -1}) == nil {
		t.Fatal("invalid demand accepted")
	}

	release, ok, err := p.TryAcquire(Budget{
		CPUThreads: 3,
		MemoryMiB:  512,
	})

	if err != nil || !ok {
		t.Fatalf("acquire: %v %v", ok, err)
	}

	if _, ok, err := p.TryAcquire(
		Budget{CPUThreads: 2},
	); ok || err != nil {
		t.Fatal("CPU budget exceeded")
	}

	release2, ok, err := p.TryAcquire(
		Budget{CPUThreads: 1},
	)

	if err != nil || !ok {
		t.Fatalf("acquire: %v %v", ok, err)
	}

	if _, ok, _ := p.TryAcquire(Budget{}); ok {
		t.Fatal("slot limit exceeded")
	}

	changed := p.Changed()

	release()
	release()

	select {
	case <-changed:
	default:
		t.Fatal("missing notification")
	}

	release2()

	all, ok, err := p.TryAcquire(Budget{
		CPUThreads: 4,
		MemoryMiB:  1024,
	})

	if err != nil || !ok {
		t.Fatal("resources leaked")
	}

	defer all()

	if _, ok, _ := p.TryAcquire(
		Budget{CPUThreads: 1},
	); ok {
		t.Fatal("double release corrupted budget")
	}
}
