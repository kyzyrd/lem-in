package lemin

import (
	"regexp"
	"strings"
)

type node struct {
	name      string
	x, y      int
	neighbore []*node
}

type rawColony struct {
}

type colony struct {
	numLems int
	rooms   node
	start   *node
	end     *node
}

func Solve(input string) ([]string, error) {
	cln, err := parseInput(input)
	if err != nil {
		return nil, err
	}

	return trySolve(cln)
}

func parseInput(input string) (colony, error) {
	cln := colony{}

	re := regexp.MustCompile(`num|room|##start|##end|links|#\w*`)

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		//check with regex input
		finding := re.FindAllStringSubmatch(input, -1)

		// some check on who is string
	}

	return cln, nil
}

func getRawColony(input string) r {

}

func trySolve(cln colony) ([]string, error) {
	var output []string

	return output, nil
}
