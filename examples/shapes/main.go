// Shapes is the simple example: one abstract class, a three-level chain, and
// a polymorphic slice.
//
//	Shape (abstract)            Area, Perimeter abstract; Name, Describe virtual
//	├── Circle
//	└── Rectangle               implements Area and Perimeter from W and H
//	    └── Square              overrides Name and Describe, calls base.Describe
//
// The C# this mirrors:
//
//	abstract class Shape {
//	    public abstract double Area();
//	    public abstract double Perimeter();
//	    public virtual string Name() => GetType().Name.ToLower();
//	    public virtual string Describe() => $"{Name()}: area={Area():F2} ...";
//	}
//	class Circle : Shape { ... }
//	class Rectangle : Shape { ... }
//	class Square : Rectangle {
//	    public override string Describe() => base.Describe() + " (all sides equal)";
//	}
package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/tbal999/compose"
)

// ---- abstract class Shape ----

type Shape interface {
	Area() float64      // abstract
	Perimeter() float64 // abstract
	Name() string       // virtual
	Describe() string   // virtual
}

type ShapeBase[S Shape] struct{ compose.Object[S] }

func (b *ShapeBase[S]) Name() string { return strings.ToLower(b.TypeName()) }

// Describe only knows about Shape, but its calls through This() reach the
// subclass's Name, Area and Perimeter.
func (b *ShapeBase[S]) Describe() string {
	s := b.This()
	return fmt.Sprintf("%-10s area=%6.2f  perimeter=%6.2f", s.Name()+":", s.Area(), s.Perimeter())
}

// ---- class Circle : Shape ----

type Circle struct {
	ShapeBase[*Circle]
	R float64
}

func (c *Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c *Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// ---- class Rectangle : Shape ----
// Rectangle can be inherited from, so it comes as a generic RectangleBase plus
// a concrete Rectangle.

type RectangleBase[S Shape] struct {
	ShapeBase[S]
	W, H float64
}

func (r *RectangleBase[S]) Area() float64        { return r.W * r.H }
func (r *RectangleBase[S]) Perimeter() float64   { return 2 * (r.W + r.H) }
func (r *RectangleBase[S]) Size() (w, h float64) { return r.W, r.H }
func (r *RectangleBase[S]) rectangle()           {}

// RectangleI is Rectangle's class interface. The unexported marker method
// means only types that embed RectangleBase satisfy it, so s.(RectangleI)
// behaves like C#'s "s is Rectangle".
type RectangleI interface {
	Shape
	Size() (w, h float64)
	rectangle()
}

type Rectangle struct{ RectangleBase[*Rectangle] }

// ---- class Square : Rectangle ----

type Square struct{ RectangleBase[*Square] }

// NewSquare is Square's constructor: it fills in Rectangle's fields.
func NewSquare(side float64) *Square {
	return compose.New(func(s *Square) { s.W, s.H = side, side })
}

func (s *Square) Describe() string {
	return s.RectangleBase.Describe() + "  (all sides equal)" // base.Describe()
}

func main() {
	shapes := []Shape{
		compose.New(func(c *Circle) { c.R = 1.5 }),
		compose.New(func(r *Rectangle) { r.W, r.H = 3, 4 }),
		NewSquare(2.5),
	}

	var total float64
	for _, s := range shapes {
		fmt.Println(s.Describe())
		total += s.Area()
	}
	fmt.Printf("total area: %.2f\n", total)

	// "s is Rectangle": true for Rectangle and Square, false for Circle.
	for _, s := range shapes {
		if r, ok := s.(RectangleI); ok {
			w, h := r.Size()
			fmt.Printf("%s is a rectangle, %gx%g\n", s.Name(), w, h)
		}
	}
}
