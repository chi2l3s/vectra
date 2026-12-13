package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("VECTRA_TEST_HELPER") != "1" {
		return
	}

	switch os.Args[len(os.Args)-1] {
	case "success":
		fmt.Fprint(os.Stdout, "hello")
		fmt.Fprint(os.Stderr, "diagnostic")
		os.Exit(0)

	case "failure":
		fmt.Fprint(os.Stderr, "failed")
		os.Exit(7)

	case "large":
		fmt.Fprint(
			os.Stderr,
			strings.Repeat("x", 100000)+"END",
		)
		os.Exit(0)

	case "sleep":
		time.Sleep(10 * time.Second)
		os.Exit(0)

	default:
		os.Exit(2)
	}
}

func helperCommand(mode string) Command {
	return Command{
		Name: os.Args[0],
		Args: []string{
			"-test.run=^TestHelperProcess$",
			"--",
			mode,
		},
		Env: []string{
			"VECTRA_TEST_HELPER=1",
		},
	}
}

func TestExecSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer

	command := helperCommand("success")
	command.Stdout = &stdout
	command.Stderr = &stderr

	result, err := (ExecRunner{}).Run(
		context.Background(),
		command,
	)

	if err != nil || result.ExitCode != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}

	if stdout.String() != "hello" ||
		stderr.String() != "diagnostic" ||
		result.StderrTail != "diagnostic" {
		t.Fatalf(
			"unexpected output: %q %q %q",
			stdout.String(),
			stderr.String(),
			result.StderrTail,
		)
	}
}

func TestExecFailure(t *testing.T) {
	result, err := (ExecRunner{}).Run(
		context.Background(),
		helperCommand("failure"),
	)

	var processErr *Error

	if !errors.As(err, &processErr) ||
		processErr.ExitCode != 7 ||
		result.ExitCode != 7 ||
		result.StderrTail != "failed" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestExecStderrLimit(t *testing.T) {
	result, err := (ExecRunner{}).Run(
		context.Background(),
		helperCommand("large"),
	)

	if err != nil ||
		len(result.StderrTail) != stderrLimit ||
		!strings.HasSuffix(result.StderrTail, "END") {
		t.Fatalf(
			"stderr bytes=%d err=%v",
			len(result.StderrTail),
			err,
		)
	}
}

func TestExecTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		200*time.Millisecond,
	)
	defer cancel()

	_, err := (ExecRunner{}).Run(
		ctx,
		helperCommand("sleep"),
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestExecMissing(t *testing.T) {
	result, err := (ExecRunner{}).Run(
		context.Background(),
		Command{
			Name: "vectra-no-such-executable-9d26a",
		},
	)

	if err == nil || result.ExitCode != -1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestExecCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	_, err := (ExecRunner{}).Run(
		ctx,
		helperCommand("success"),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
