package pipeline

import (
	"fmt"
	"strings"
)

type Graph struct {
	tasks []Task
}

func NewGraph(tasks ...Task) (*Graph, error) {
	if len(tasks) == 0 {
		return nil, fmt.Errorf("empty pipeline")
	}

	nodes := cloneTasks(tasks)
	known := make(map[string]bool, len(nodes))

	for _, t := range nodes {
		if strings.TrimSpace(t.ID) == "" ||
			t.Run == nil {
			return nil, fmt.Errorf(
				"invalid task %q", t.ID,
			)
		}

		if known[t.ID] {
			return nil, fmt.Errorf(
				"duplicate task %q", t.ID,
			)
		}

		if err := t.Resources.Validate(); err != nil {
			return nil, fmt.Errorf(
				"task %q: %w", t.ID, err,
			)
		}

		known[t.ID] = true
	}

	incoming := make(map[string]int, len(nodes))
	children := make(map[string][]string, len(nodes))

	var ready []string

	for _, t := range nodes {
		seen := make(
			map[string]bool,
			len(t.DependsOn),
		)

		for _, dep := range t.DependsOn {
			if !known[dep] ||
				dep == t.ID ||
				seen[dep] {
				return nil, fmt.Errorf(
					"invalid dependency %q for task %q",
					dep,
					t.ID,
				)
			}

			seen[dep] = true

			children[dep] = append(
				children[dep],
				t.ID,
			)
		}

		incoming[t.ID] = len(t.DependsOn)

		if len(t.DependsOn) == 0 {
			ready = append(ready, t.ID)
		}
	}

	visited := 0

	for head := 0; head < len(ready); head++ {
		visited++

		for _, id := range children[ready[head]] {
			incoming[id]--

			if incoming[id] == 0 {
				ready = append(ready, id)
			}
		}
	}

	if visited != len(nodes) {
		return nil, fmt.Errorf(
			"pipeline contains a dependency cycle",
		)
	}

	return &Graph{tasks: nodes}, nil
}

func (g *Graph) Tasks() []Task {
	return cloneTasks(g.tasks)
}

func cloneTasks(tasks []Task) []Task {
	result := append([]Task(nil), tasks...)

	for i := range result {
		result[i].DependsOn = append(
			[]string(nil),
			result[i].DependsOn...,
		)
	}

	return result
}
