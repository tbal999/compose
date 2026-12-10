package main

import (
	"io"
	"strings"
	"testing"
)

func TestBattleUsesEveryOverride(t *testing.T) {
	var log strings.Builder
	w := NewWorld(&log,
		NewWarrior("Brunhild"), NewMage("Ozric"), NewCleric("Sera"),
		NewGoblin("Snik"), NewGoblin("Grub"), NewDragon("Vyrm"),
		NewStorm(4, 5),
	)
	if got := w.Run(30); got != "the heroes" {
		t.Fatalf("winner = %q", got)
	}
	for _, want := range []string{
		"shield-bashes",   // Warrior.Act override, then base.Act
		"casts Fireball",  // Mage.Act override
		"Sera prays",      // Cleric.ChooseTarget + Act overrides
		"Vyrm is stunned", // stun set by Warrior, checked in Creature.Tick
		"roars!",          // BossBase.TakeDamage calling abstract Enrage
		"breathes fire",   // Dragon.Act override
		"Vyrm falls!",     // base OnDeath reached through BossBase.OnDeath
		"drops a legendary chest",
		"lightning strikes", // a non-Creature Entity in the same list
	} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("battle log is missing %q", want)
		}
	}
}

func TestStrongestTargetsAreChosenVirtually(t *testing.T) {
	w := NewWorld(io.Discard, NewMage("M"), NewWarrior("W"), NewGoblin("G"))
	g := Living[Monster](w)[0]
	if got := g.ChooseTarget(w).Name(); got != "W" {
		t.Fatalf("goblin targets %q, want the warrior (highest Power)", got)
	}
}
