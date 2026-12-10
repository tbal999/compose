// Arena is the complex example: a turn-based battle built on a five-level
// class hierarchy.
//
//	Entity (abstract)               Tick abstract; Alive, Describe virtual; Init constructor
//	├── Storm                       not a creature; hits everyone every few turns
//	└── Creature (abstract)         Tick is a template method; Mitigate, Act, OnDeath hooks
//	    ├── Hero (abstract)         targets the weakest monster
//	    │   ├── Warrior             overrides Mitigate (armour) and Act (calls base.Act)
//	    │   ├── Mage                overrides Act, sometimes calls base.Act
//	    │   └── Cleric              overrides ChooseTarget and Act to heal allies
//	    └── Monster (abstract)      targets the strongest hero
//	        ├── Goblin              inherits everything
//	        └── Boss (abstract)     overrides TakeDamage to call abstract Enrage at half HP
//	            └── Dragon          implements Enrage; overrides Mitigate and Act
//
// What it demonstrates:
//   - virtual calls from a base class reaching subclasses (Creature.Tick calls
//     ChooseTarget and Act; Creature.TakeDamage calls Mitigate and OnDeath)
//   - abstract members enforced at compile time (Entity.Tick, Creature.ChooseTarget,
//     Boss.Enrage)
//   - base calls at every level (Warrior.Act, BossBase.TakeDamage, BossBase.Describe)
//   - constructor chaining (CreatureBase.Init calls EntityBase.Init; NewX
//     constructors call the protected initCreature)
//   - nominal "is" tests (Living[Hero], Cleric checking target.(Hero))
//   - a single []Entity holding every class
package main

import (
	"fmt"
	"os"
)

func main() {
	w := NewWorld(os.Stdout,
		NewWarrior("Brunhild"),
		NewMage("Ozric"),
		NewCleric("Sera"),
		NewGoblin("Snik"),
		NewGoblin("Grub"),
		NewDragon("Vyrm"),
		NewStorm(4, 5),
	)

	fmt.Print("Roster:\n", w)
	winner := w.Run(30)
	fmt.Printf("\nAfter %d turns, %s win.\n%s", w.Turn, winner, w)
}
