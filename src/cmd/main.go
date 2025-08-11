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

	solution, err := lemin.Solve(string(input))
	if err != nil {
		log.Fatal(err.Error())
	}

	fmt.Printf("%s\n", input)
	for _, line := range solution {
		fmt.Println(line)
	}
}
