package main

import "C"
import "unsafe"
import "reflect"

var Symbols = map[string]map[string]reflect.Value{}

func GetSymbols() unsafe.Pointer {
	return unsafe.Pointer(&Symbols)
}
func main() {}
