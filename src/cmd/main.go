package main

import (
	"fmt"
	"lem-in/internal/lemin"
	"log"
	"os"
)

func main() {
	fileName := os.Args[1]

	input, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err.Error())
	}
	// fmt.Println(string(input))
	// fmt.Println("===================================================================================================")

	solution, err := lemin.Solve(string(input))
	if err != nil {
		log.Fatal(err.Error())
	}

	for _, line := range solution {
		fmt.Println(string(line))
	}
}
