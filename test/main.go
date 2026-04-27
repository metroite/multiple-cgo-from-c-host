package main

import (
	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

func main() {
	var err error

	i1 := interp.New(interp.Options{})
	i2 := interp.New(interp.Options{})

	_, err = i1.Eval(`
package shared
var Hello = "Ge"
var Version = 1.0
func Greet(name string) string { return "Hi " + name }
`)

	sharedMap := i1.Symbols("shared")

	i2.Use(stdlib.Symbols)

	bridge := interp.Exports{}
	for pkgName, symbols := range sharedMap {
		bridge[pkgName+"/"+pkgName] = symbols
	}
	i2.Use(bridge)

	_, err = i2.Eval(`
import (
    "fmt"
    "shared"
)

func main() {
    fmt.Println(shared.Hello)
    fmt.Println(shared.Version)
    fmt.Println(shared.Greet("User"))
}
`)
	if err != nil {
		panic(err)
	}
}
