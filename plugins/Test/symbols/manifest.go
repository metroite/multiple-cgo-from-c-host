package main

import "C"
import "reflect"
import "unsafe"
import "runtime"

var pinner runtime.Pinner
var Symbols = map[string]map[string]reflect.Value{}

//export GetSymbols
func GetSymbols() unsafe.Pointer {
	pinner.Pin(&Symbols)
	return unsafe.Pointer(&Symbols)
}

func main() {}
