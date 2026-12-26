// embedding: Built from parts (one possible solution)

package embedding

import "fmt"

type Engine struct{ running bool }

func (e *Engine) Start() { e.running = true }

func (e *Engine) Status() string {
	if e.running {
		return "running"
	}
	return "off"
}

type Mower struct {
	Engine
	Blades int
}

type Drone struct {
	Engine
	Altitude int
}

func (d *Drone) Status() string {
	return fmt.Sprintf("%s at %dm", d.Engine.Status(), d.Altitude)
}
