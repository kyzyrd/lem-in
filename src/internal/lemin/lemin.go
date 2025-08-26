package lemin

//--------------------------------------------------------------------------------------|

type nodeMark int

const (
	MARK_PIT_STOP nodeMark = iota
	MARK_HIGWAY
	MARK_CROSSROAD
	MARK_TERMINAL
	MARK_SE
)

type AntID int
type Path []*node

type intent struct {
	ant     *lem
	next    *node
	edge    [2]*node
	pathIdx int
}

type Scheduler struct {
	paths  []Path
	queues [][]*lem
	total  int
}

type lem struct {
	id   AntID
	path Path
	pos  int
	last *node
}

type node struct {
	name       string
	x, y       int
	mark       nodeMark
	neighbores []*node
}

type rawColony struct {
	numLems int
	rooms   []string
	start   *string
	end     *string
	links   []string
}

type colony struct {
	numLems int
	rooms   map[string]*node
	start   *node
	end     *node
}

//--------------------------------------------------------------------------------------|

// maxSS := findMaxSS
// La := 1
// for (allPaths != maxSS) {
// 	La += maxSS - curPath.SS+1
// }

// steps := maxSS + (numPaths + numLems - La - 1)/numPaths

// type variant struct {
// 	La int
// 	Paths []Path
// }

// getSteps(numLems)int
// Run(numLems)[]string

// type lem struct {
// 	curPos int
// 	program []*node
// 	id int
// }

// nextStep
// getId
