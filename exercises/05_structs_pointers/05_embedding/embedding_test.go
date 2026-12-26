package embedding

import "testing"

func TestMower(t *testing.T) {
	m := Mower{Blades: 2}
	m.Start()
	if got := m.Status(); got != "running" {
		t.Errorf("mower status = %q, want %q", got, "running")
	}
}

func TestDrone(t *testing.T) {
	d := Drone{Altitude: 30}
	if got := d.Status(); got != "off at 30m" {
		t.Errorf("drone status = %q, want %q", got, "off at 30m")
	}
	d.Start()
	if got := d.Status(); got != "running at 30m" {
		t.Errorf("drone status = %q, want %q", got, "running at 30m")
	}
}
