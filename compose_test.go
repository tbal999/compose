package compose_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tbal999/compose"
)

// A three-level hierarchy: Animal (abstract) -> Dog -> Puppy (sealed),
// plus Dog as a concrete sealed class of its own.

type Animal interface {
	Name() string
	Sound() string    // abstract
	Describe() string // virtual
}

type AnimalBase[S Animal] struct {
	compose.Object[S]
	name  string
	trace *[]string
}

func (a *AnimalBase[S]) Init() {
	a.name = "unnamed"
	a.log("Animal.Init")
}

func (a *AnimalBase[S]) log(s string) {
	if a.trace != nil {
		*a.trace = append(*a.trace, s)
	}
}

func (a *AnimalBase[S]) Name() string     { return a.name }
func (a *AnimalBase[S]) Describe() string { return a.This().Name() + " says " + a.This().Sound() }

type DogI interface {
	Animal
	dog()
}

type DogBase[S DogI] struct{ AnimalBase[S] }

func (*DogBase[S]) dog()          {}
func (*DogBase[S]) Sound() string { return "woof" }

type Dog struct{ DogBase[*Dog] }

type Puppy struct {
	DogBase[*Puppy]
	initialised bool
}

func (p *Puppy) Init() {
	p.DogBase.Init() // : base()
	p.initialised = true
	p.log("Puppy.Init")
}

func (*Puppy) Sound() string      { return "yip" }
func (p *Puppy) Describe() string { return "tiny " + p.DogBase.Describe() }

type Cat struct{ AnimalBase[*Cat] }

func (*Cat) Sound() string { return "meow" }

func TestVirtualDispatch(t *testing.T) {
	animals := []Animal{
		compose.New(func(d *Dog) { d.name = "Rex" }),
		compose.New(func(p *Puppy) { p.name = "Bit" }),
		compose.New(func(c *Cat) { c.name = "Tom" }),
	}
	var got []string
	for _, a := range animals {
		got = append(got, a.Describe())
	}
	want := []string{"Rex says woof", "tiny Bit says yip", "Tom says meow"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestInitChainRunsBaseFirstThenSetup(t *testing.T) {
	// Preallocate so the trace is installed before Init runs.
	var trace []string
	var q Puppy
	q.trace = &trace
	compose.Construct(&q, func(p *Puppy) { p.name = "Bit"; p.log("setup") })

	want := []string{"Animal.Init", "Puppy.Init", "setup"}
	if !slices.Equal(trace, want) {
		t.Fatalf("got %q, want %q", trace, want)
	}
	if !q.initialised || q.Name() != "Bit" {
		t.Fatalf("Init or setup didn't apply: %+v", q.name)
	}
}

func TestInitDefaultsApplyWithoutSetup(t *testing.T) {
	d := compose.New[Dog]()
	if d.Name() != "unnamed" {
		t.Fatalf("Name() = %q, want the Init default", d.Name())
	}
}

func TestNominalTypeTest(t *testing.T) {
	animals := []Animal{compose.New[Dog](), compose.New[Puppy](), compose.New[Cat]()}
	var dogs []string
	for _, a := range animals {
		if _, ok := a.(DogI); ok {
			dogs = append(dogs, a.(interface{ TypeName() string }).TypeName())
		}
	}
	if want := []string{"Dog", "Puppy"}; !slices.Equal(dogs, want) {
		t.Fatalf("dogs = %q, want %q", dogs, want)
	}
}

func TestTypeNameIsMostDerived(t *testing.T) {
	p := compose.New[Puppy]()
	if got := p.AnimalBase.TypeName(); got != "Puppy" {
		t.Fatalf("TypeName() from the base = %q, want Puppy", got)
	}
}

func TestConstructInPlace(t *testing.T) {
	pack := make([]Dog, 3)
	for i := range pack {
		compose.Construct(&pack[i])
	}
	for i := range pack {
		if pack[i].This() != &pack[i] {
			t.Fatalf("pack[%d].This() doesn't point at itself", i)
		}
	}
}

func TestThisPanicsWhenNotConstructed(t *testing.T) {
	var d Dog
	if d.Constructed() {
		t.Fatal("zero value reports Constructed")
	}
	msg := mustPanic(t, func() { d.Describe() })
	if !strings.Contains(msg, "*compose_test.Dog") || !strings.Contains(msg, "compose.New") {
		t.Fatalf("unhelpful panic message: %s", msg)
	}
}

func TestConstructTwicePanics(t *testing.T) {
	d := compose.New[Dog]()
	msg := mustPanic(t, func() { compose.Construct(d) })
	if !strings.Contains(msg, "constructed twice") {
		t.Fatalf("panic = %q", msg)
	}
}

func TestConstructNilPanics(t *testing.T) {
	mustPanic(t, func() { compose.Construct[Dog]((*Dog)(nil)) })
}

func mustPanic(t *testing.T, f func()) (msg string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected a panic")
		}
		msg, _ = r.(string)
	}()
	f()
	return ""
}
