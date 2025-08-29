package colony

//--------------------------------------------------------------------------------------|

type Node struct {
	Name      string  `json:"Name"`
	X         int     `json:"X"`
	Y         int     `json:"Y"`
	Neighbors []*Node `json:"-"`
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
