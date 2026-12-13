package process

import "context"

type Runner interface {
	Run(ctx context.Context, command Command) (Result, error)
}
