package composable

import (
	"fmt"
	"reflect"
)

// Object is the root of every class hierarchy. Embed it, directly or through
// a base class, in every class. S is the most-derived type, always a pointer
// such as *Circle.
type Object[S any] struct {
	noCopy noCopy
	self   S
	bound  bool
}

// This returns the most-derived object, like C#'s this. Method calls made
// through it are virtual: they reach the most-derived override.
//
// It panics if the object was not created with [New] or [Construct].
func (o *Object[S]) This() S {
	if !o.bound {
		panic(fmt.Sprintf("composable: This() called on %s that was not constructed; create it with composable.New or composable.Construct",
			reflect.TypeFor[S]()))
	}
	return o.self
}

// Constructed reports whether the object was created with [New] or [Construct].
func (o *Object[S]) Constructed() bool { return o.bound }

// TypeName returns the name of the most-derived type, like C#'s
// GetType().Name. For a *Circle it returns "Circle".
func (o *Object[S]) TypeName() string {
	t := reflect.TypeFor[S]()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Name()
}

func (o *Object[S]) bindSelf(s S)         { o.self, o.bound = s, true }
func (o *Object[S]) boundSelf() (S, bool) { return o.self, o.bound }

// Class is satisfied by *T when T is a class, meaning T embeds Object[*T]
// somewhere in its chain of base classes. Use it as a constraint to write
// generic factories:
//
//	func Spawn[T any, PT composable.Class[T]](w *World) PT {
//	    e := composable.New[T, PT]()
//	    w.Add(e)
//	    return e
//	}
type Class[T any] interface {
	*T
	bindSelf(*T)
	boundSelf() (*T, bool)
}

// Initializer is implemented by classes with a parameterless constructor.
// [New] and [Construct] call Init after wiring This, so Init may call virtual
// methods. An override of Init must call its base class's Init.
type Initializer interface {
	Init()
}

// New allocates and constructs a T. It wires This, calls Init if T has one,
// then applies each setup function in order, like a C# object initializer:
//
//	c := composable.New(func(c *Circle) { c.R = 2 })
//	d := composable.New[Dog]()
func New[T any, PT Class[T]](setup ...func(PT)) PT {
	return Construct[T, PT](new(T), setup...)
}

// Construct is [New] for a T that is already allocated, such as an element of
// a slice or a field of a larger struct.
//
// It panics if p is nil or has already been constructed. A copy of a
// constructed object may be constructed again, which points its This at the
// copy.
func Construct[T any, PT Class[T]](p PT, setup ...func(PT)) PT {
	if p == nil {
		panic(fmt.Sprintf("composable: Construct called with a nil %T", p))
	}
	if self, ok := p.boundSelf(); ok && self == (*T)(p) {
		panic(fmt.Sprintf("composable: %T constructed twice", p))
	}
	p.bindSelf(p)
	if i, ok := any(p).(Initializer); ok {
		i.Init()
	}
	for _, f := range setup {
		f(p)
	}
	return p
}

// noCopy makes go vet's copylocks check report copies of objects, whose This
// would still point at the original.
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}
