package user

import "github.com/Nitesh000/golangling/solutions/08_packages/02_import_cycle/order"

type User struct {
	Name   string
	Orders []order.Order
}

func (u *User) Buy(item string) {
	u.Orders = append(u.Orders, order.New(u.Name, item))
}
