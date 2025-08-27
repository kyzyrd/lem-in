package lemin

//--------------------------------------------------------------------------------------|

type nodeMark int

const (
	MARK_PIT_STOP nodeMark = iota
	MARK_HIGHWAY
	MARK_CROSSROAD
	MARK_TERMINAL
	MARK_SE
)

type AntID int
type Path []*node

type intent struct {
	ant     *lem
	next    *node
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
}

//--------------------------------------------------------------------------------------|

type node struct {
	name      string
	x, y      int
	mark      nodeMark
	neighbors []*node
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
