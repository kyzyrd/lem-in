package lemin

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

//--------------------------------------------------------------------------------------|

type node struct {
	name      string
	x, y      int
	neighbore []*node
}

type RawColony struct {
	numLems  int
	rooms    []string
	start    *string
	end      *string
	links    []string
	comments []string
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
		fmt.Println("ERROR: invalid data format 11")
		os.Exit(1)
	}

	if !validateRawColony(rawCln) {
		fmt.Println("ERROR: invalid data format 22")
		os.Exit(1)
	}

	return cln, nil
}

//--------------------------------------------------------------------------------------|

func getRawColony(input string) (RawColony, error) {
	rawCln := RawColony{}

	pattern := `^\s*\d+\s*$|^\s*(\d+|\w+)\s+\d+\s+\d+\s*$|^\s*##\s*start\s*$|^\s*##\s*end\s*$|^\s*(\d+|\w+)\s*-\s*(\d+|\w+)\s*$|^\s*#.*$`

	re := regexp.MustCompile(pattern)

	lines := strings.Split(input, "\n")
	var lastTag string
	for _, line := range lines {
		matches := re.FindStringSubmatch(line)
		// 	if matches == nil {
		// 		continue
		// 	}

		// 	groupNames := re.SubexpNames()

		// 	for i, name := range groupNames {
		// 		if i == 0 || matches[i] == "" {
		// 			continue
		// 		}

		// 		switch name {
		// 		case "numLems":
		// 			val, err := strconv.Atoi(matches[i])
		// 			if err != nil {
		// 				return rawCln, err
		// 			}
		// 			rawCln.numLems = val

		// 		case "room":
		// 			rawCln.rooms = append(rawCln.rooms, matches[i])
		// 			if lastTag == "start" {
		// 				rawCln.start = &rawCln.rooms[len(rawCln.rooms)-1]
		// 			} else if lastTag == "end" {
		// 				rawCln.end = &rawCln.rooms[len(rawCln.rooms)-1]
		// 			}
		// 			lastTag = ""

		// 		case "start":
		// 			lastTag = "start"

		// 		case "end":
		// 			lastTag = "end"

		// 		case "link":
		// 			rawCln.links = append(rawCln.links, matches[i])

		// 		case "comment":
		// 			rawCln.comments = append(rawCln.comments, matches[i])
		// 		}
		// 	}

	}

	// fmt.Printf("numLems: %d\n", rawCln.numLems)
	// fmt.Printf("rooms: %v\n", rawCln.rooms)
	// fmt.Printf("start: %v\n", *rawCln.start)
	// fmt.Printf("end: %v\n", *rawCln.end)
	// fmt.Printf("links: %v\n", rawCln.links)
	// fmt.Printf("comments: %v\n", rawCln.comments)

	return rawCln, nil
}

//--------------------------------------------------------------------------------------|

func validateRawColony(rawCln RawColony) bool {

	return true
}

//--------------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	var solution []string

	return solution, nil
}
