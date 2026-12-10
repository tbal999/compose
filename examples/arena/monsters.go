package main

import "github.com/tbal999/compose"

// ---- abstract class Monster : Creature ----

type Monster interface {
	Creature
	monster()
}

type MonsterBase[S Monster] struct{ CreatureBase[S] }

func (*MonsterBase[S]) monster() {}

// Monsters go for the biggest threat.
func (m *MonsterBase[S]) ChooseTarget(w *World) Creature { return strongest(Living[Hero](w)) }

// ---- class Goblin : Monster ----
// Implements nothing itself: everything is inherited.

type Goblin struct{ MonsterBase[*Goblin] }

func NewGoblin(name string) *Goblin {
	return compose.New(func(m *Goblin) { m.initCreature(name, 22, 6) })
}

// ---- abstract class Boss : Monster ----
// Adds a second phase. BossBase overrides TakeDamage to detect the phase
// change, then calls Enrage, which every concrete boss must implement.

type Boss interface {
	Monster
	Enraged() bool
	Enrage(w *World) // abstract
}

type BossBase[S Boss] struct {
	MonsterBase[S]
	enraged bool
}

func (b *BossBase[S]) Enraged() bool { return b.enraged }

func (b *BossBase[S]) TakeDamage(w *World, from Entity, damage int) {
	b.MonsterBase.TakeDamage(w, from, damage) // base.TakeDamage
	if b.Alive() && !b.enraged && b.hp*2 <= b.maxHP {
		b.enraged = true
		b.This().Enrage(w) // abstract, implemented by the concrete boss
	}
}

func (b *BossBase[S]) OnDeath(w *World) {
	b.MonsterBase.OnDeath(w)
	w.Logf("  %s drops a legendary chest", b.name)
}

func (b *BossBase[S]) Describe() string {
	d := b.MonsterBase.Describe()
	if b.enraged {
		d += " [ENRAGED]"
	}
	return d
}

// ---- class Dragon : Boss ----
// Five levels down: Object -> Entity -> Creature -> Monster -> Boss -> Dragon.

type Dragon struct {
	BossBase[*Dragon]
	scales int
}

func NewDragon(name string) *Dragon {
	return compose.New(func(m *Dragon) {
		m.initCreature(name, 140, 11)
		m.scales = 2
	})
}

func (m *Dragon) Mitigate(damage int) int { return max(1, damage-m.scales) }

func (m *Dragon) Enrage(w *World) {
	m.power += 4
	m.scales = 0
	w.Logf("  %s roars! Its scales crack, but its power rises to %d", m.name, m.power)
}

func (m *Dragon) Act(w *World, target Creature) {
	if !m.Enraged() || w.Turn%2 == 1 {
		m.BossBase.Act(w, target)
		return
	}
	w.Logf("%s breathes fire", m.name)
	for _, h := range Living[Hero](w) {
		h.TakeDamage(w, m, m.Power()/2)
	}
}
