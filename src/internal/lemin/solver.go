package lemin

//--------------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	var solution []string

	// res := findAllPathsBFS(cln.start, cln.end)
	// "has solution": false,
	// "find all paths": false,
	// "shedule" : false

	return solution, nil
}

//--------------------------------------------------------------------------------------|

func findAllPathsBFS(start, end *node) [][]*node {
	queue := make([]*node, 0)
	visited := make([]*node, 0)
	waysBack := make(map[*node]*node)
	allPaths := make([][]*node, 0)

	visit(&queue, &visited, start)

	for len(queue) > 0 {
		cur := getNext(&queue)

		if cur == end {
			allPaths = append(allPaths, createPath(waysBack, start, end))
		}

		for _, ngbr := range cur.neighbores {
			if ngbr == end || notVisited(visited, ngbr) {
				visit(&queue, &visited, ngbr)
				waysBack[ngbr] = cur
			}
		}
	}

	return nil
}

//--------------------------------------------------------------------------------------|

func visit(queue, visited *[]*node, next *node) {
	*queue = append(*queue, next)
	if notVisited(*visited, next) {
		*visited = append(*visited, next)
	}
}

//--------------------------------------------------------------------------------------|

func getNext(queue *[]*node) *node {
	next := (*queue)[0]
	*queue = (*queue)[1:]

	return next
}

//--------------------------------------------------------------------------------------|

func createPath(waysBack map[*node]*node, start, end *node) []*node {
	path := make([]*node, 0)

	for cur := end; cur != start; cur = waysBack[cur] {
		path = append([]*node{cur}, path...)
	}
	path = append([]*node{start}, path...)

	return path
}

//--------------------------------------------------------------------------------------|

func notVisited(visited []*node, who *node) bool {
	for _, item := range visited {
		if item == who {
			return false
		}
	}

	return true
}
