package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hey")
	godotenv.Load()
	fmt.Println(os.Environ())
}
