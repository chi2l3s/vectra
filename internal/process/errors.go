package process

import "fmt"

type Error struct {
	Name     string
	ExitCode int
	Cause    error
}

func (e *Error) Error() string {
	return fmt.Sprintf(
		"process %q (exit code %d): %v",
		e.Name,
		e.ExitCode,
		e.Cause,
	)
}

func (e *Error) Unwrap() error {
	return e.Cause
}
