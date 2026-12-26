// first_test: Your first test
//
// Time to switch sides: Clamp in clamp.go is correct, and YOU write the test.
//
// Behind the scenes we then break Clamp in several ways and run your test
// against each broken version. Your test has to notice every time.
//
//	got := Double(2)
//	if got != 4 {
//		t.Errorf("Double(2) = %d, want 4", got)
//	}
//
// YOUR TASK: test Clamp well enough to catch all planted bugs.
//
// Check it:  go run . check first_test
// Stuck?     go run . hint first_test

package firsttest

import "testing"

func TestClamp(t *testing.T) {
	// TODO: this test never complains, so it catches nothing.
	Clamp(5, 1, 10)
}
