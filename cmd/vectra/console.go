package main

import (
	"fmt"
	"os"
	"time"

	"github.com/chi2l3s/vectra/engine"
)

func consoleEvent(e engine.Event) {
	switch e.Kind {
	case engine.EventPhase:
		fmt.Fprintf(
			os.Stderr,
			"\n  > %s\n",
			e.Phase,
		)

	case engine.EventTaskStart:
		fmt.Fprintf(
			os.Stderr,
			"  [START] %-16s\n",
			e.TaskID,
		)

	case engine.EventProgress:
		fmt.Fprintf(
			os.Stderr,
			"  [ RUN ] %-16s %9s  %5.2fx\n",
			e.TaskID,
			e.Encoded.Round(time.Millisecond),
			e.Speed,
		)

	case engine.EventTaskEnd:
		if e.Err != nil {
			fmt.Fprintf(
				os.Stderr,
				"  [FAIL]  %s: %v\n",
				e.TaskID,
				e.Err,
			)
		} else {
			fmt.Fprintf(
				os.Stderr,
				"  [ OK ]  %s\n",
				e.TaskID,
			)
		}

	case engine.EventDone:
		fmt.Fprintln(
			os.Stderr,
			"\n  [DONE] Package published",
		)

	case engine.EventFailed:
		fmt.Fprintln(
			os.Stderr,
			"\n  [STOP] Processing failed",
		)
	}
}
