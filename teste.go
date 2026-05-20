package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("data.json")
	if err != nil {
		return
	}

	fmt.Println(*file)
}
