// https://chatgpt.com/c/687de856-b188-8000-8c05-437caaecf141
package interfaceeg

import (
	"fmt"
	"math"
)

// Interface
type Shape interface {
	Area() float64
}

// Structs
type Circle struct {
	Radius float64
}

type Rectangle struct {
	Length float64
	Width  float64
}

// Implementing the interface
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}

// Function that works for any Shape
func PrintArea(s Shape) {
	fmt.Println("Area:", s.Area())
}

func main() {
	c := Circle{Radius: 5}
	r := Rectangle{Length: 4, Width: 6}

	// Polymorphic function usage
	PrintArea(c)
	PrintArea(r)

	// Even storing different types in the same slice
	shapes := []Shape{c, r}

	for _, shape := range shapes {
		PrintArea(shape)
	}
}

// Interfaces in Go are behavioral contracts, not data contracts.
// 🚀 Analogy:
//
// Think of Shape like a "person who can speak English."
//
//     Go doesn’t care about the person’s age, gender, or nationality.
//
//     If they can speak English, they're treated as part of that group.
