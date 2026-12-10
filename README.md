# compose

C#-style class inheritance for Go, built on generics: virtual methods, overrides, `base` calls, abstract members checked at compile time, constructor chaining, and multi-level hierarchies.

```sh
go get github.com/tbal999/compose
```

```go
type Shape interface {
	Area() float64    // abstract
	Describe() string // virtual
}

type ShapeBase[S Shape] struct{ compose.Object[S] }

func (b *ShapeBase[S]) Describe() string {
	return fmt.Sprintf("%s area=%.2f", b.TypeName(), b.This().Area()) // virtual call
}

type Circle struct {
	ShapeBase[*Circle] // : Shape
	R float64
}

func (c *Circle) Area() float64 { return math.Pi * c.R * c.R }

c := compose.New(func(c *Circle) { c.R = 2 })
c.Describe() // "Circle area=12.57"
```

Forget `Area` and the build fails: `*Circle does not satisfy Shape (missing method Area)`.

## API

| | |
|---|---|
| `Object[S]` | Embed in the root of every hierarchy. `S` is the most-derived type. |
| `o.This()` | The most-derived object. Calls through it are virtual. |
| `o.TypeName()` | Most-derived type name, like `GetType().Name`. |
| `New[T](setup...)` | Allocate, wire `This`, run `Init()`, then each setup func. |
| `Construct(&t, setup...)` | Same, for a value that's already allocated. |
| `Class[T]` | Constraint for writing generic factories. |

## Mapping from C#

| C# | Go |
|---|---|
| `class Animal` (inheritable) | `interface Animal` + `type AnimalBase[S Animal] struct{ compose.Object[S] }` |
| `class Dog : Animal` | `type Dog struct{ AnimalBase[*Dog] }` |
| `class Dog : Animal`, itself inheritable | `type DogBase[S Dog] struct{ AnimalBase[S] }` |
| `abstract` member | listed in the interface, not implemented by the base |
| `this.Speak()` in a base | `b.This().Speak()` |
| `base.Speak()` | `d.AnimalBase.Speak()` |
| `: base()` constructor | `func (d *Dog) Init() { d.AnimalBase.Init(); ... }` |
| `new Dog { Name = "Rex" }` | `compose.New(func(d *Dog) { d.name = "Rex" })` |
| `a is Dog` | `a.(Dog)` where `Dog` includes an unexported marker method |

## Rules

- Create objects with `New` or `Construct`. `This()` on an object created any other way panics with a message naming the type.
- Don't copy objects after construction: the copy's `This` still points at the original. `go vet` reports copies.
- An override of `Init` must call its base class's `Init`.

## Examples

- [examples/shapes](examples/shapes/main.go): the simple one. An abstract `Shape`, a three-level chain (`Shape → Rectangle → Square`), and a polymorphic slice.
- [examples/arena](examples/arena/main.go): the complex one. A turn-based battle on a five-level hierarchy (`Entity → Creature → Monster → Boss → Dragon`), with template methods, hooks, abstract phase changes, constructor chaining and nominal type tests.

```sh
go run ./examples/shapes
go run ./examples/arena
go test ./...
```
