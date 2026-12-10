// Package composable brings C#-style class inheritance to Go: virtual methods,
// overrides, base calls, abstract members, constructor chaining and
// multi-level hierarchies, all type-checked at compile time.
//
// # The problem it solves
//
// Go embedding promotes methods but does not dispatch virtually: when a method
// on an embedded base calls another method, it always calls the base's own
// version, never the outer type's override. C# code like
//
//	abstract class Shape {
//	    public abstract double Area();
//	    public virtual string Describe() => $"area={Area()}";
//	}
//
// has no direct Go equivalent, because Describe has no way to reach the
// derived type's Area.
//
// composable fixes this by giving every object a typed reference to its
// most-derived self. Calls made through [Object.This] are virtual.
//
// # The pattern
//
// Each class has two parts: an interface listing its members (the "vtable"),
// and a struct implementing the non-abstract ones. A class that can be
// inherited from is generic over S, the most-derived type:
//
//	type Shape interface {
//	    Area() float64    // abstract: ShapeBase doesn't implement it
//	    Describe() string // virtual: ShapeBase implements it, subclasses may override
//	}
//
//	type ShapeBase[S Shape] struct{ composable.Object[S] }
//
//	func (b *ShapeBase[S]) Describe() string {
//	    return fmt.Sprint("area=", b.This().Area()) // virtual call
//	}
//
//	type Circle struct {
//	    ShapeBase[*Circle] // : Shape
//	    R float64
//	}
//
//	func (c *Circle) Area() float64 { return math.Pi * c.R * c.R }
//
//	c := composable.New(func(c *Circle) { c.R = 2 })
//
// The constraint S Shape is what makes members abstract: if Circle forgot
// Area, then ShapeBase[*Circle] would fail to compile with
// "*Circle does not satisfy Shape (missing method Area)".
//
// # Mapping from C#
//
//	C#                                Go with composable
//	--------------------------------  ---------------------------------------------
//	abstract class Animal             interface Animal + type AnimalBase[S Animal] struct{ composable.Object[S] }
//	class Cat : Animal                type Cat struct{ AnimalBase[*Cat] }
//	class Dog : Animal (inheritable)  interface Dog + type DogBase[S Dog] struct{ AnimalBase[S] }
//	class Puppy : Dog                 type Puppy struct{ DogBase[*Puppy] }
//	sealed class                      any class that isn't generic over S
//	abstract member                   in the interface, not implemented by the base
//	virtual / override                implement in base / redefine in derived
//	this.Speak()                      b.This().Speak()
//	base.Speak()                      p.DogBase.Speak()
//	new Cat()                         composable.New[Cat]()
//	new Cat { Name = "Tom" }          composable.New(func(c *Cat) { c.Name = "Tom" })
//	Puppy() : base() { ... }          func (p *Puppy) Init() { p.DogBase.Init(); ... }
//	GetType().Name                    b.TypeName()
//	x is Derived / x as Derived       type assertion against a marker interface (see below)
//
// # Type tests
//
// Go interfaces are structural, so x.(IDog) also matches an unrelated type
// that happens to have the same methods. To make a class test nominal, like
// C#'s "is", give the class an unexported marker method and include it in the
// class's interface:
//
//	type Dog interface { Animal; dog() }
//	func (*DogBase[S]) dog() {}
//
// Now only types that embed DogBase satisfy Dog, and a.(Dog) is true for Dog
// and every subclass of it.
//
// # Rules
//
//   - Always create objects with [New] or [Construct]. Calling This on an
//     object that wasn't constructed panics with a message naming the type.
//   - Don't copy objects after construction: the copy's This still points at
//     the original. go vet reports copies (see the copylocks check).
//   - An override of Init must call the base's Init, just as a C# constructor
//     calls base().
package composable
