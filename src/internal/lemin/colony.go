package lemin

//--------------------------------------------------------------------------------------|

type node struct {
	name      string
	x, y      int
	neighbors []*node
}

type colony struct {
	numLems int
	rooms   map[string]*node
	start   *node
	end     *node
}

type rawColony struct {
	numLems int
	rooms   []string
	start   *string
	end     *string
	links   []string
}
