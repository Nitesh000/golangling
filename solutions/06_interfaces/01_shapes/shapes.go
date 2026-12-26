// shapes: If it quacks (one possible solution)

package shapes

import "math"

type Shape interface {
	Area() float64
}

type Square struct{ Side float64 }

type Circle struct{ Radius float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

// Largest returns the shape with the biggest area, or nil without shapes.
func Largest(shapes ...Shape) Shape {
	var best Shape
	for _, s := range shapes {
		if best == nil || s.Area() > best.Area() {
			best = s
		}
	}
	return best
}
