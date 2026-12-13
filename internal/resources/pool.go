package resources

import (
	"fmt"
	"sync"
)

type Pool struct {
	mu sync.Mutex

	capacity    Budget
	available   Budget
	maxParallel int
	active      int

	changed chan struct{}
}

func NewPool(
	capacity Budget,
	maxParallel int,
) (*Pool, error) {
	if err := capacity.Validate(); err != nil {
		return nil, err
	}

	if maxParallel <= 0 {
		return nil, fmt.Errorf(
			"max parallel muse be positive",
		)
	}

	return &Pool{
		capacity:    capacity,
		available:   capacity,
		maxParallel: maxParallel,
		changed:     make(chan struct{}),
	}, nil
}

func (p *Pool) Check(demand Budget) error {
	if err := demand.Validate(); err != nil {
		return err
	}

	if !demand.Fits(p.capacity) {
		return fmt.Errorf(
			"demand %+v exceeds capacity %+v",
			demand,
			p.capacity,
		)
	}

	return nil
}

func (p *Pool) Changed() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.changed
}

func (p *Pool) TryAcquire(
	demand Budget,
) (release func(), ok bool, err error) {
	if err := p.Check(demand); err != nil {
		return nil, false, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.active >= p.maxParallel || !demand.Fits(p.available) {
		return nil, false, nil
	}

	p.available = p.available.sub(demand)
	p.active++

	var once sync.Once

	return func() {
		once.Do(func() {
			p.mu.Lock()
			defer p.mu.Unlock()

			p.available = p.available.add(demand)
			p.active--

			close(p.changed)
			p.changed = make(chan struct{})
		})
	}, true, nil
}
