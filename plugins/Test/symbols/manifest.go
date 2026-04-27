package main

import (
	"fmt"
	"reflect"

	"github.com/joho/godotenv"
)

var Symbols = map[string]map[string]reflect.Value{}

func GetSymbols() *map[string]map[string]reflect.Value {

	fmt.Println("symbols loaded")
	return &Symbols
}

func main() {
	fmt.Printf("Map content: %v\n", Symbols)
	Symbols["github.com/joho/godotenv/godotenv"] = map[string]reflect.Value{
		// function, constant and variable definitions
		"Exec":           reflect.ValueOf(godotenv.Exec),
		"Load":           reflect.ValueOf(godotenv.Load),
		"Marshal":        reflect.ValueOf(godotenv.Marshal),
		"Overload":       reflect.ValueOf(godotenv.Overload),
		"Parse":          reflect.ValueOf(godotenv.Parse),
		"Read":           reflect.ValueOf(godotenv.Read),
		"Unmarshal":      reflect.ValueOf(godotenv.Unmarshal),
		"UnmarshalBytes": reflect.ValueOf(godotenv.UnmarshalBytes),
		"Write":          reflect.ValueOf(godotenv.Write),
	}
	fmt.Printf("Map content: %v\n", Symbols)
	fmt.Println("hello :)")
}
