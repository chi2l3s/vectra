package pipeline

import (
	"context"

	"github.com/chi2l3s/vectra/internal/resources"
)

type Task struct {
	ID        string
	DependsOn []string
	Resources resources.Budget
	Run       func(context.Context) error
}
