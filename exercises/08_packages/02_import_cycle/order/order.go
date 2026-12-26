// import_cycle: Bug hunt: the snake that bites itself
//
// Packages may not import each other in a circle. When that happens, one of
// them usually knows more than it needs to.
//
// YOUR TASK: user needs order, that's fine. Free order from user, then adapt
// the call in user/user.go.
//
// Check it:  go run . check import_cycle
// Stuck?     go run . hint import_cycle

package order

import "github.com/Nitesh000/golangling/exercises/08_packages/02_import_cycle/user"

type Order struct{ Label string }

func New(u user.User, item string) Order {
	return Order{Label: item + " for " + u.Name}
}
