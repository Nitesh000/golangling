package constructors

import "testing"

func TestInventory(t *testing.T) {
	inv := NewInventory()
	inv.Add("bolt", 10)
	inv.Add("nut", 5)
	inv.Add("bolt", 2)
	inv.Add("ghost", -3)
	if got := inv.Kinds(); got != 2 {
		t.Errorf("Kinds = %d, want 2", got)
	}
	if inv.Take("bolt", 13) {
		t.Error("took 13 bolts although there are only 12")
	}
	if !inv.Take("bolt", 12) {
		t.Error("couldn't take the 12 bolts that are there")
	}
	if got := inv.Kinds(); got != 1 {
		t.Errorf("Kinds after taking all bolts = %d, want 1", got)
	}
	if inv.Take("unicorn", 1) {
		t.Error("took a unicorn from an inventory without unicorns")
	}
}
