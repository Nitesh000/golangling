// embedding: Built from parts
//
// Go has no inheritance. Instead, types are built from other types. Embedding
// a type lends its methods to the outer one:
//
//	type Car struct {
//		Engine        // no field name
//		Seats int
//	}
//	car.Start()       // Engine's method
//
// YOUR TASK: embed Engine in both machines, and give Drone its own Status.
//
// Check it:  go run . check embedding
// Stuck?     go run . hint embedding

package embedding

type Engine struct{ running bool }

func (e *Engine) Start() { e.running = true }

func (e *Engine) Status() string {
	if e.running {
		return "running"
	}
	return "off"
}

// TODO: a Mower is an Engine plus Blades (int).
type Mower struct {
	Blades int
}

// TODO: a Drone is an Engine plus an Altitude (int). Its Status is the
// engine's status followed by the altitude: "running at 30m".
type Drone struct {
	Altitude int
}
