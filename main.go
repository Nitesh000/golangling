// Golangling: learn Go by fixing, finishing and building small programs.
//
//	go run .          open the interactive dashboard
//	go run . check    check the exercise you are on
//	go run . help     see everything else
package main

import (
	"os"

	"github.com/Nitesh000/golangling/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
