package main

import (
	"fmt"
	lemin "lem-in/internal"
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
		fmt.Fprintln(os.Stderr, string(line))
	}

	fmt.Printf("\ncount steps \033[\033[1;38;2;;255;m%d\033[m\n\n", len(solution))
}

//--------------------------------------------------------------------------------------|

func PrintSepLine(pow int) {
	sepLine := "="
	for i := 0; i < pow; i++ {
		sepLine += sepLine
	}
	fmt.Println(sepLine)
}
