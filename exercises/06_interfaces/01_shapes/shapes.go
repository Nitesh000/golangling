// shapes: If it quacks
//
// An interface is a list of methods. Any type that has them fits:
//
//	type Shape interface {
//		Area() float64
//	}
//
// YOUR TASK: make Square and Circle shapes, and write Largest.
//
// Check it:  go run . check shapes
// Stuck?     go run . hint shapes

package shapes

type Shape interface {
	Area() float64
}

type Square struct{ Side float64 }

type Circle struct{ Radius float64 }

// TODO: add the methods.

// Largest returns the shape with the biggest area, or nil without shapes.
func Largest(shapes ...Shape) Shape {
	// TODO
	return nil
}
