package engine

import (
	"sync"
	"time"
)

type EventKind string

const (
	EventPhase     EventKind = "phase"
	EventTaskStart EventKind = "task-start"
	EventTaskEnd   EventKind = "task-end"
	EventProgress  EventKind = "progress"
	EventDone      EventKind = "done"
	EventFailed    EventKind = "failed"
)

type Event struct {
	Kind    EventKind
	Phase   string
	TaskID  string
	Encoded time.Duration
	Frame   int64
	Speed   float64
	Err     error
}

func eventEmitter(
	callback func(Event),
) func(Event) {
	var mu sync.Mutex

	return func(e Event) {
		if callback == nil {
			return
		}

		mu.Lock()
		defer mu.Unlock()

		callback(e)
	}
}
