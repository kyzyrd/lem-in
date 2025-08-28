package lemin

//--------------------------------------------------------------------------------------|

func getPaths(graph *FlowGraph, nodeIndices map[*node]GraphIndex, start, end *node) []Path {
	var paths []Path
	source := nodeIndices[start].Out
	sink := nodeIndices[end].In

	vertexToNode := make(map[int]*node)
	for n, idx := range nodeIndices {
		vertexToNode[idx.In] = n
		vertexToNode[idx.Out] = n
	}

	for {
		pathVertices, found := extractPathVertices(graph, source, sink)
		if !found {
			break
		}

		path := verticesToPath(pathVertices, vertexToNode)
		if isValidPath(path, start, end) {
			paths = append(paths, path)
		}
	}

	return paths
}

//--------------------------------------------------------------------------------------|

func extractPathVertices(graph *FlowGraph, source, sink int) ([]int, bool) {
	pathVertices := []int{source}
	cur := source

	for cur != sink {
		next := -1
		for edgeIndex := range graph.Adj[cur] {
			edge := &graph.Adj[cur][edgeIndex]
			if edge.Flow > 0 {
				next = edge.To

				edge.Flow--
				graph.Adj[next][edge.Rev].Flow++

				break
			}
		}
		if next == -1 {
			return nil, false
		}
		pathVertices = append(pathVertices, next)
		cur = next
	}

	return pathVertices, true
}

//--------------------------------------------------------------------------------------|

func verticesToPath(vertices []int, vertexToNode map[int]*node) Path {
	var path Path
	seen := make(map[*node]bool)

	for _, v := range vertices {
		if node, exists := vertexToNode[v]; exists && !seen[node] {
			path = append(path, node)
			seen[node] = true
		}
	}

	return path
}

//--------------------------------------------------------------------------------------|

func isValidPath(path Path, start, end *node) bool {
	if len(path) == 0 {
		return false
	}
	return path[0] == start && path[len(path)-1] == end
}

//--------------------------------------------------------------------------------------|

func distributeAnts(paths []Path, numAnts int) []int {
	if len(paths) == 0 {
		return nil
	}
	if len(paths) == 1 {
		return []int{numAnts}
	}

	pathLengths := make([]int, len(paths))
	for i, path := range paths {
		pathLengths[i] = len(path) - 1
	}

	antsPerPath := make([]int, len(paths))
	remainingAnts := numAnts
	for remainingAnts > 0 {
		bestPath := 0
		minScore := pathLengths[0] + antsPerPath[0]
		for i := 1; i < len(paths); i++ {
			score := pathLengths[i] + antsPerPath[i]
			if score < minScore {
				bestPath = i
				minScore = score
			}
		}
		antsPerPath[bestPath]++
		remainingAnts--
	}
	return antsPerPath
}
