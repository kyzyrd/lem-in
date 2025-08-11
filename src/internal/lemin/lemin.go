package lemin

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

type node struct {
	name      string
	x, y      int
	neighbore []*node
}

type RawColony struct {
	numLems int
	rooms   []string
	start   *string
	end     *string
	links   []string
}

type colony struct {
	numLems int
	rooms   node
	start   *node
	end     *node
}

//--------------------------------------------------------------------------------------|

func Solve(input string) ([]string, error) {
	cln, err := parseInput(input)
	if err != nil {
		return nil, err
	}

	return trySolve(cln)
}

//--------------------------------------------------------------------------------------|

func parseInput(input string) (colony, error) {
	cln := colony{}

	rawCln, err := getRawColony(input)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		os.Exit(1)
	}

	if !validateRawColony(rawCln) {
		fmt.Println("ERROR: invalid data format")
		os.Exit(1)
	}

	return cln, nil
}

//--------------------------------------------------------------------------------------|

func getRawColony(input string) (RawColony, error) {
	rawCln := RawColony{}

	numLemsPtrn := regexp.MustCompile(`^\s*\d+\s*$`)
	roomPtrn := regexp.MustCompile(`^\s*(\d+|\w+)\s+\d+\s+\d+\s*$`)
	startPtrn := regexp.MustCompile(`^\s*##\s*start\s*$`)
	endPtrn := regexp.MustCompile(`^\s*##\s*end\s*$`)
	linkPtrn := regexp.MustCompile(`^\s*(\d+|\w+)\s*-\s*(\d+|\w+)\s*$`)

	// full regexp ^\s*\d+\s*$|^\s*(\d+|\w+)\s+\d+\s+\d+\s*$|^\s*##\s*start\s*$|^\s*##\s*end\s*$|^\s*(\d+|\w+)\s*-\s*(\d+|\w+)\s*$|^\s*#.*$

	lines := strings.Split(input, "\n")

	for i := 0; i < len(lines); i++ {
		switch {
		case numLemsPtrn.MatchString(lines[i]):
			if n, err := strconv.Atoi(strings.TrimSpace(lines[i])); err == nil {
				rawCln.numLems = n
			}

		case startPtrn.MatchString(lines[i]):
			if i+1 < len(lines) && roomPtrn.MatchString(lines[i+1]) {
				rawCln.rooms = append(rawCln.rooms, lines[i+1])
				rawCln.start = &rawCln.rooms[len(rawCln.rooms)-1]
				i++
			}

		case endPtrn.MatchString(lines[i]):
			if i+1 < len(lines) && roomPtrn.MatchString(lines[i+1]) {
				rawCln.rooms = append(rawCln.rooms, lines[i+1])
				rawCln.end = &rawCln.rooms[len(rawCln.rooms)-1]
				i++
			}

		case roomPtrn.MatchString(lines[i]):
			rawCln.rooms = append(rawCln.rooms, lines[i])

		case linkPtrn.MatchString(lines[i]):
			rawCln.links = append(rawCln.links, lines[i])
		}
	}

	// fmt.Printf("numLems: %d\n", rawCln.numLems)
	// fmt.Printf("rooms: %v\n", rawCln.rooms)
	// fmt.Printf("start: %v\n", *rawCln.start)
	// fmt.Printf("end: %v\n", *rawCln.end)
	// fmt.Printf("links: %v\n", rawCln.links)

	return rawCln, nil
}

//--------------------------------------------------------------------------------------|

func validateRawColony(rawCln RawColony) bool {
	if rawCln.numLems < 1 {
		fmt.Println("ERROR: invalid data format, invalid number of Ants")
		os.Exit(1)
	}
	if rawCln.start == nil {
		fmt.Println("ERROR: invalid data format, no start room found")
		os.Exit(1)
	}
	if rawCln.end == nil {
		fmt.Println("ERROR: invalid data format, no end room found")
		os.Exit(1)
	}

	return true
}

//--------------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	var solution []string

	// message if no solution exists
	return solution, nil
}
