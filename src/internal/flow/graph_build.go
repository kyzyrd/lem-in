package flow

import "lem-in/internal/colony"

//--------------------------------------------------------------------------------------|

func BuildFlowGraph(cln *colony.Colony) (*FlowGraph, map[*colony.Node]GraphIndex, int, int) {
	nodes := collectNodes(cln)
	nodeIndices := assignNodeIndices(nodes)

	totalVertices := len(nodes) * 2
	graph := NewFlowGraph(totalVertices)

	addRoomEdges(graph, nodeIndices, cln)
	addNeighborEdges(graph, nodeIndices)

	source := nodeIndices[cln.Start].Out
	sink := nodeIndices[cln.End].In
	return graph, nodeIndices, source, sink
}

//--------------------------------------------------------------------------------------|

func collectNodes(cln *colony.Colony) []*colony.Node {
	nodes := make([]*colony.Node, 0, len(cln.Rooms))
	for _, room := range cln.Rooms {
		nodes = append(nodes, room)
	}
	return nodes
}

//--------------------------------------------------------------------------------------|

func assignNodeIndices(nodes []*colony.Node) map[*colony.Node]GraphIndex {
	nodeIndices := make(map[*colony.Node]GraphIndex, len(nodes))
	for i, n := range nodes {
		nodeIndices[n] = GraphIndex{In: i * 2, Out: i*2 + 1}
	}
	return nodeIndices
}

//--------------------------------------------------------------------------------------|

func addRoomEdges(graph *FlowGraph, indices map[*colony.Node]GraphIndex, cln *colony.Colony) {
	for room, idx := range indices {
		capacity := 1
		if room == cln.Start || room == cln.End {
			capacity = cln.NumAnts
		}
		graph.AddEdge(idx.In, idx.Out, capacity)
	}
}

//--------------------------------------------------------------------------------------|

func addNeighborEdges(graph *FlowGraph, indices map[*colony.Node]GraphIndex) {
	for room, idx := range indices {
		for _, neighbor := range room.Neighbors {
			neighborIdx := indices[neighbor]
			graph.AddEdge(idx.Out, neighborIdx.In, 1)
		}
	}
}
