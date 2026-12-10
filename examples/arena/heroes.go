package main

import "github.com/tbal999/compose"

// ---- abstract class Hero : Creature ----
// The unexported hero() marker makes c.(Hero) a nominal "c is Hero" test.

type Hero interface {
	Creature
	hero()
}

type HeroBase[S Hero] struct{ CreatureBase[S] }

func (*HeroBase[S]) hero() {}

// Heroes focus fire on the weakest monster.
func (h *HeroBase[S]) ChooseTarget(w *World) Creature { return weakest(Living[Monster](w)) }

// ---- class Warrior : Hero ----
// Overrides a hook (Mitigate) and a step (Act), calling base.Act.

type Warrior struct {
	HeroBase[*Warrior]
	armour  int
	attacks int
}

func NewWarrior(name string) *Warrior {
	return compose.New(func(h *Warrior) {
		h.initCreature(name, 60, 9)
		h.armour = 3
	})
}

func (h *Warrior) Mitigate(damage int) int { return max(1, damage-h.armour) }

func (h *Warrior) Act(w *World, target Creature) {
	h.attacks++
	if h.attacks%3 == 0 {
		w.Logf("%s shield-bashes %s", h.name, target.Name())
		target.Stun(1)
	}
	h.HeroBase.Act(w, target) // base.Act
}

// ---- class Mage : Hero ----
// Overrides Act and only sometimes calls the base version.

type Mage struct {
	HeroBase[*Mage]
	mana int
}

func NewMage(name string) *Mage {
	return compose.New(func(h *Mage) { h.initCreature(name, 35, 6) })
}

func (h *Mage) Act(w *World, target Creature) {
	if h.mana >= 10 {
		h.mana -= 10
		w.Logf("%s casts Fireball", h.name)
		for _, m := range Living[Monster](w) {
			m.TakeDamage(w, h, 2*h.Power())
		}
		return
	}
	h.mana += 5
	h.HeroBase.Act(w, target)
}

// ---- class Cleric : Hero ----
// Overrides ChooseTarget so that the "target" is sometimes an ally, and Act
// to heal allies instead of attacking them.

type Cleric struct{ HeroBase[*Cleric] }

func NewCleric(name string) *Cleric {
	return compose.New(func(h *Cleric) { h.initCreature(name, 40, 4) })
}

func (h *Cleric) ChooseTarget(w *World) Creature {
	if ally := weakest(Living[Hero](w)); ally != nil && ally.HP()*2 < ally.MaxHP() {
		return ally
	}
	return h.HeroBase.ChooseTarget(w)
}

func (h *Cleric) Act(w *World, target Creature) {
	if _, isHero := target.(Hero); isHero {
		w.Logf("%s prays", h.name)
		target.Heal(w, h, 18)
		return
	}
	h.HeroBase.Act(w, target)
}
