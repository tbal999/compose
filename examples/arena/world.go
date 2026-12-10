package main

import (
	"fmt"
	"io"
	"strings"
)

// World only knows about Entity. Everything else is reached through virtual
// calls on the entities themselves.
type World struct {
	Turn     int
	entities []Entity
	out      io.Writer
}

func NewWorld(out io.Writer, es ...Entity) *World {
	return &World{entities: es, out: out}
}

func (w *World) Logf(format string, args ...any) {
	fmt.Fprintf(w.out, format+"\n", args...)
}

// Living returns the living entities that are a T, where T is a class
// interface such as Hero or Monster.
func Living[T Entity](w *World) []T {
	var out []T
	for _, e := range w.entities {
		if t, ok := e.(T); ok && e.Alive() {
			out = append(out, t)
		}
	}
	return out
}

func (w *World) String() string {
	var b strings.Builder
	for _, e := range w.entities {
		mark := " "
		if !e.Alive() {
			mark = "✝"
		}
		fmt.Fprintf(&b, " %s %s\n", mark, e.Describe())
	}
	return b.String()
}

// Run plays turns until one side is wiped out or maxTurns pass, and returns
// the winner.
func (w *World) Run(maxTurns int) string {
	for w.Turn = 1; w.Turn <= maxTurns; w.Turn++ {
		w.Logf("\n-- turn %d --", w.Turn)
		for _, e := range w.entities {
			e.Tick(w)
			if winner := w.winner(); winner != "" {
				return winner
			}
		}
	}
	return "nobody (time ran out)"
}

func (w *World) winner() string {
	switch {
	case len(Living[Hero](w)) == 0:
		return "the monsters"
	case len(Living[Monster](w)) == 0:
		return "the heroes"
	}
	return ""
}
