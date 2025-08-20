package main

import (
	"fmt"
	"lem-in/internal/lemin"
	"log"
	"os"
)

//--------------------------------------------------------------------------------------|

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

	fmt.Println(string(input))
	PrintSepLine(6)
	for _, line := range solution {
		fmt.Println(string(line))
	}
}

//--------------------------------------------------------------------------------------|

func PrintSepLine(pow int) {
	sepLine := "="
	for i := 0; i < pow; i++ {
		sepLine += sepLine
	}
	fmt.Println(sepLine)
}
