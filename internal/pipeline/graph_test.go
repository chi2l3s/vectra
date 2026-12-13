package pipeline

import (
	"context"
	"testing"
)

func TestGraphValidation(t *testing.T) {
	run := func(context.Context) error {
		return nil
	}

	a := Task{
		ID:  "a",
		Run: run,
	}

	b := Task{
		ID:        "b",
		DependsOn: []string{"a"},
		Run:       run,
	}

	cases := [][]Task{
		nil,

		{a, a},

		{a, {
			ID:        "b",
			Run:       run,
			DependsOn: []string{"missing"},
		}},

		{a, {
			ID:        "b",
			Run:       run,
			DependsOn: []string{"a", "a"},
		}},

		{{
			ID:        "a",
			Run:       run,
			DependsOn: []string{"a"},
		}},

		{{
			ID:        "a",
			Run:       run,
			DependsOn: []string{"b"},
		}, b},

		{{ID: "empty"}},
	}

	for i, tasks := range cases {
		if _, err := NewGraph(tasks...); err == nil {
			t.Fatalf(
				"invalid graph %d accepted", i,
			)
		}
	}

	g, err := NewGraph(b, a)

	if err != nil {
		t.Fatal(err)
	}

	b.DependsOn[0] = "changed"

	copy := g.Tasks()
	copy[0].DependsOn[0] = "changed again"

	if g.Tasks()[0].DependsOn[0] != "a" {
		t.Fatal("graph was mutated")
	}
}
