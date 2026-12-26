package cycle

import (
	"testing"

	"github.com/Nitesh000/golangling/solutions/08_packages/02_import_cycle/user"
)

func TestBuy(t *testing.T) {
	u := user.User{Name: "Ada"}
	u.Buy("book")
	if len(u.Orders) != 1 || u.Orders[0].Label != "book for Ada" {
		t.Errorf("orders = %+v, want one labelled %q", u.Orders, "book for Ada")
	}
}
