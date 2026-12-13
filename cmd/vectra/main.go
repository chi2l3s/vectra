package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vectra:", err)

		stop()
		os.Exit(1)
	}
}

func run(
	ctx context.Context,
	args []string,
) error {
	if len(args) == 0 {
		usage()
		return nil
	}

	switch args[0] {
	case "process":
		return runProcess(ctx, args[1:])

	case "doctor":
		return runDoctor(ctx, args[1:])

	case "version", "--version":
		fmt.Println(version)
		return nil

	case "help", "-h", "--help":
		usage()
		return nil

	default:
		return fmt.Errorf(
			"unknown command %q", args[0],
		)
	}
}

func usage() {
	fmt.Println(`Vectra media worker

Usage:
  vectra process <source> --output <directory> [options]
  vectra doctor [options]
  vectra version

Use vectra process --help for processing options.`)
}
