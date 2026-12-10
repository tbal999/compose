package main

import "fmt"

// ---- abstract class Creature : Entity ----
// Has HP, attacks, and dies. Tick is a template method: the turn sequence is
// fixed here, and subclasses customise the steps it calls through This().

type Creature interface {
	Entity
	HP() int
	MaxHP() int
	Power() int                                   // virtual
	Mitigate(damage int) int                      // virtual hook: default takes full damage
	TakeDamage(w *World, from Entity, damage int) // virtual
	Heal(w *World, from Entity, amount int)       // virtual
	Stun(turns int)                               // virtual
	ChooseTarget(w *World) Creature               // abstract
	Act(w *World, target Creature)                // virtual: default is a basic attack
	OnDeath(w *World)                             // virtual hook
}

type CreatureBase[S Creature] struct {
	EntityBase[S]
	hp, maxHP, power int
	status           map[string]int // effect name -> turns remaining
}

// Init overrides Entity's constructor, so it calls the base first, like
// C#'s ": base()".
func (c *CreatureBase[S]) Init() {
	c.EntityBase.Init()
	c.status = map[string]int{}
}

// initCreature is a "protected" constructor for subclasses to call with
// their stats, like C#'s ": base(name, hp, power)".
func (c *CreatureBase[S]) initCreature(name string, hp, power int) {
	c.name, c.hp, c.maxHP, c.power = name, hp, hp, power
}

func (c *CreatureBase[S]) HP() int        { return c.hp }
func (c *CreatureBase[S]) MaxHP() int     { return c.maxHP }
func (c *CreatureBase[S]) Power() int     { return c.power }
func (c *CreatureBase[S]) Alive() bool    { return c.hp > 0 } // overrides Entity.Alive
func (c *CreatureBase[S]) Stun(turns int) { c.status["stunned"] += turns }

func (c *CreatureBase[S]) Describe() string {
	return fmt.Sprintf("%s %3d/%-3d hp", c.EntityBase.Describe(), c.hp, c.maxHP)
}

func (c *CreatureBase[S]) Mitigate(damage int) int { return damage }

func (c *CreatureBase[S]) TakeDamage(w *World, from Entity, damage int) {
	if c.hp == 0 {
		return
	}
	self := c.This()
	dealt := self.Mitigate(damage) // virtual: Warrior's armour, Dragon's scales
	c.hp = max(0, c.hp-dealt)
	w.Logf("  %s takes %d from %s (%d/%d)", c.name, dealt, from.Name(), c.hp, c.maxHP)
	if c.hp == 0 {
		self.OnDeath(w) // virtual
	}
}

func (c *CreatureBase[S]) Heal(w *World, from Entity, amount int) {
	before := c.hp
	c.hp = min(c.maxHP, c.hp+amount)
	w.Logf("  %s heals %s for %d (%d/%d)", from.Name(), c.name, c.hp-before, c.hp, c.maxHP)
}

func (c *CreatureBase[S]) OnDeath(w *World) { w.Logf("  %s falls!", c.name) }

func (c *CreatureBase[S]) Act(w *World, target Creature) {
	self := c.This()
	w.Logf("%s attacks %s", c.name, target.Name())
	target.TakeDamage(w, self, self.Power())
}

// Tick is the template method. Subclasses override the steps, not Tick.
func (c *CreatureBase[S]) Tick(w *World) {
	self := c.This()
	if !self.Alive() {
		return
	}
	if c.status["stunned"] > 0 {
		c.status["stunned"]--
		w.Logf("%s is stunned", c.name)
		return
	}
	if target := self.ChooseTarget(w); target != nil {
		self.Act(w, target)
	}
}

// weakest and strongest are targeting helpers used by several subclasses.
func weakest[T Creature](cs []T) Creature {
	var best Creature
	for _, c := range cs {
		if best == nil || c.HP() < best.HP() {
			best = c
		}
	}
	return best
}

func strongest[T Creature](cs []T) Creature {
	var best Creature
	for _, c := range cs {
		if best == nil || c.Power() > best.Power() {
			best = c
		}
	}
	return best
}
