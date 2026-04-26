package main

import "C"
import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"unsafe"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

var registrationDone = make(chan struct{})
var i = interp.New(interp.Options{
	// Pass environment variables as a slice of "KEY=VALUE" strings
	Env: []string{
		"APP_MODE=production",
		"DEBUG=true",
	},
})

//export GoHost_RegisterVendor
func GoHost_RegisterVendor(ptr unsafe.Pointer) {
	fmt.Println("From go-host: Hello")
	symbols := (*map[string]map[string]reflect.Value)(ptr)
	fmt.Println("From go-host: Ptr:", symbols)
	i.Use(*symbols)
	close(registrationDone)
}

func main() {
	var err error

	i.Use(stdlib.Symbols)

	<-registrationDone

	data, err := os.ReadFile(filepath.Join("plugins", "Test", "main.go"))
	i.Eval(string(data))

	if err != nil {
		panic(err)
	}
}
