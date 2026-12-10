package main

import (
	"fmt"

	"github.com/tbal999/compose"
)

// ---- abstract class Entity ----
// Anything that lives in the World and acts each turn.

type Entity interface {
	ID() int
	Name() string
	Alive() bool      // virtual: Entity is always alive, Creature overrides
	Tick(w *World)    // abstract
	Describe() string // virtual
}

type EntityBase[S Entity] struct {
	compose.Object[S]
	id   int
	name string
}

var nextID int

// Init is Entity's parameterless constructor. compose.New runs it
// automatically; subclasses that override Init call it first.
func (e *EntityBase[S]) Init() {
	nextID++
	e.id = nextID
}

func (e *EntityBase[S]) ID() int      { return e.id }
func (e *EntityBase[S]) Name() string { return e.name }
func (e *EntityBase[S]) Alive() bool  { return true }

func (e *EntityBase[S]) Describe() string {
	return fmt.Sprintf("#%d %-9s %-8s", e.id, e.name, e.TypeName())
}

// ---- class Storm : Entity ----
// Not a creature: it has no HP, can't be targeted, and never dies. It shows
// that World handles every Entity the same way.

type Storm struct {
	EntityBase[*Storm]
	every, damage int
}

func NewStorm(every, damage int) *Storm {
	return compose.New(func(s *Storm) {
		s.name, s.every, s.damage = "Storm", every, damage
	})
}

func (s *Storm) Tick(w *World) {
	if w.Turn%s.every != 0 {
		return
	}
	w.Logf("%s: lightning strikes everyone", s.name)
	for _, c := range Living[Creature](w) {
		c.TakeDamage(w, s, s.damage)
	}
}
