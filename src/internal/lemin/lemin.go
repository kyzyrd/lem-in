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

type lemState struct {
	id   AntID
	path Path
	pos  int
	last *node
}

type node struct {
	name       string
	x, y       int
	mark       nodeMark
	endStps    map[*node]int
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
