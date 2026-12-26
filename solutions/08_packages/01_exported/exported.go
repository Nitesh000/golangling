// exported: Capital letters matter (one possible solution)

package exported

import "github.com/Nitesh000/golangling/solutions/08_packages/01_exported/coffee"

func Morning() (string, int) {
	return coffee.Brew(coffee.Order{Strong: true, Cups: 2})
}
