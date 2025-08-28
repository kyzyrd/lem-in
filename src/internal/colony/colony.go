package colony

//--------------------------------------------------------------------------------------|

type Node struct {
	Name      string
	X, Y      int
	Neighbors []*Node
}

type Colony struct {
	NumAnts int
	Rooms   map[string]*Node
	Start   *Node
	End     *Node
}

type RawColony struct {
	NumAnts int
	Rooms   []string
	Start   *string
	End     *string
	Links   []string
}
