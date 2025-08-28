package lemin

//--------------------------------------------------------------------------------------|

func buildFlowGraph(cln *colony) (*FlowGraph, map[*node]GraphIndex, int, int) {
	nodes := collectNodes(cln)
	nodeIndices := assignNodeIndices(nodes)

	totalVertices := len(nodes) * 2
	graph := newFlowGraph(totalVertices)

	addRoomEdges(graph, nodeIndices, cln)
	addNeighborEdges(graph, nodeIndices, nodes, cln)

	source := nodeIndices[cln.start].Out
	sink := nodeIndices[cln.end].In
	return graph, nodeIndices, source, sink
}

//--------------------------------------------------------------------------------------|

func collectNodes(cln *colony) []*node {
	nodes := make([]*node, 0, len(cln.rooms))
	for _, room := range cln.rooms {
		nodes = append(nodes, room)
	}
	return nodes
}

//--------------------------------------------------------------------------------------|

func assignNodeIndices(nodes []*node) map[*node]GraphIndex {
	nodeIndices := make(map[*node]GraphIndex)
	for i, room := range nodes {
		nodeIndices[room] = GraphIndex{In: i * 2, Out: i*2 + 1}
	}
	return nodeIndices
}

//--------------------------------------------------------------------------------------|

func addRoomEdges(graph *FlowGraph, nodeIndices map[*node]GraphIndex, cln *colony) {
	for room, idx := range nodeIndices {
		capacity := 1
		if room == cln.start || room == cln.end {
			capacity = cln.numLems
		}
		graph.addEdge(idx.In, idx.Out, capacity)
	}
}

//--------------------------------------------------------------------------------------|

func addNeighborEdges(graph *FlowGraph, nodeIndices map[*node]GraphIndex, nodes []*node, cln *colony) {
	for _, room := range nodes {
		if room == cln.end {
			continue
		}

		roomIdx := nodeIndices[room]
		for _, neighbor := range room.neighbors {
			if neighbor == cln.start {
				continue
			}

			neighborIdx := nodeIndices[neighbor]
			graph.addEdge(roomIdx.Out, neighborIdx.In, 1)
		}
	}
}
