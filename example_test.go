package composable_test

import (
	"fmt"

	"composable"
)

// Vehicle is an abstract class: Wheels is abstract, Describe is virtual.
type Vehicle interface {
	Wheels() int
	Describe() string
}

type VehicleBase[S Vehicle] struct{ composable.Object[S] }

func (v *VehicleBase[S]) Describe() string {
	return fmt.Sprintf("%s with %d wheels", v.TypeName(), v.This().Wheels())
}

type Car struct{ VehicleBase[*Car] }

func (*Car) Wheels() int { return 4 }

type Bike struct{ VehicleBase[*Bike] }

func (*Bike) Wheels() int        { return 2 }
func (b *Bike) Describe() string { return b.VehicleBase.Describe() + " (no engine)" }

// A base class method calling an abstract member, and a subclass overriding a
// virtual member while still calling the base version.
func Example() {
	for _, v := range []Vehicle{composable.New[Car](), composable.New[Bike]()} {
		fmt.Println(v.Describe())
	}
	// Output:
	// Car with 4 wheels
	// Bike with 2 wheels (no engine)
}

type Counter struct {
	composable.Object[*Counter]
	n int
}

func (c *Counter) Init() { c.n = 1 }

// Init runs before the setup functions, like a C# constructor runs before an
// object initializer.
func ExampleNew() {
	c := composable.New(func(c *Counter) { c.n *= 10 })
	fmt.Println(c.n)
	// Output: 10
}

// Construct builds objects that are already allocated, such as slice elements.
func ExampleConstruct() {
	fleet := make([]Car, 2)
	for i := range fleet {
		composable.Construct(&fleet[i])
	}
	fmt.Println(fleet[1].Describe())
	// Output: Car with 4 wheels
}
