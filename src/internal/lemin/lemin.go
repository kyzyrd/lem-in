package lemin

//--------------------------------------------------------------------------------------|

type node struct {
	name       string
	x, y       int
	neighbores []*node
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
