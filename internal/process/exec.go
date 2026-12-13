package process

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	stderrLimit = 64 * 1024
	waitDelay   = 2 * time.Second
)

type ExecRunner struct{}

var _ Runner = ExecRunner{}

func (ExecRunner) Run(
	ctx context.Context,
	command Command,
) (Result, error) {
	result := Result{ExitCode: -1}

	if strings.TrimSpace(command.Name) == "" {
		return result, &Error{
			Name:     command.Name,
			ExitCode: -1,
			Cause:    errors.New("executable is required"),
		}
	}

	cmd := exec.CommandContext(
		ctx,
		command.Name,
		command.Args...,
	)

	cmd.Dir = command.Dir

	if len(command.Env) > 0 {
		cmd.Env = append(cmd.Environ(), command.Env...)
	}

	cmd.WaitDelay = waitDelay
	cmd.Stdout = command.Stdout

	tail := &tailBuffer{limit: stderrLimit}

	cmd.Stderr = tail

	if command.Stderr != nil {
		cmd.Stderr = io.MultiWriter(
			tail,
			command.Stderr,
		)
	}

	started := time.Now()

	err := cmd.Run()

	result.Duration = time.Since(started)
	result.StderrTail = tail.String()

	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}

	if err == nil {
		return result, nil
	}

	if ctxErr := ctx.Err(); ctxErr != nil &&
		!errors.Is(err, ctxErr) {
		err = errors.Join(err, ctxErr)
	}

	return result, &Error{
		Name:     command.Name,
		ExitCode: result.ExitCode,
		Cause:    err,
	}
}
