package main

import (
	"fmt"
	"unsafe"

	"github.com/pkujhd/goloader"
)

func main() {
	linker, err := goloader.ReadObjs([]string{"plguins/Test/symbols"}, []string{"main"})

	symPtr := make(map[string]uintptr)
	err = goloader.RegSymbol(symPtr)
	err = goloader.RegSymbol(symPtr)
	if err != nil {
		panic(err)
	}

	codeModule, err := goloader.Load(linker, symPtr)

	runFuncPtr, ok := codeModule.Syms["main.main"]
	if !ok || runFuncPtr == 0 {
		panic(fmt.Errorf("Load error! not find function: %s", "main.main"))
	}
	funcPtrContainer := (uintptr)(unsafe.Pointer(&runFuncPtr))
	runFunc := *(*func() any)(unsafe.Pointer(&funcPtrContainer))
	res := runFunc()
	fmt.Println("Success", res)

	codeModule.Unload()
	fmt.Println("Done")
}
