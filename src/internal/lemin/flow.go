package lemin

import (
	"container/list"
	"math"
)

//--------------------------------------------------------------------------------------|

type FlowEdge struct {
	To   int
	Rev  int
	Cap  int
	Flow int
}

type FlowGraph struct {
	Adj [][]FlowEdge
}

type GraphIndex struct {
	In, Out int
}

// --------------------------------------------------------------------------------------|

func newFlowGraph(vertexCount int) *FlowGraph {
	return &FlowGraph{Adj: make([][]FlowEdge, vertexCount)}
}

// --------------------------------------------------------------------------------------|

func (graph *FlowGraph) addEdge(from, to, capacity int) {
	forwardEdge := FlowEdge{To: to, Rev: len(graph.Adj[to]), Cap: capacity}
	reverseEdge := FlowEdge{To: from, Rev: len(graph.Adj[from]), Cap: 0}
	graph.Adj[from] = append(graph.Adj[from], forwardEdge)
	graph.Adj[to] = append(graph.Adj[to], reverseEdge)
}

// --------------------------------------------------------------------------------------|

func (graph *FlowGraph) residualCapacity(from, edgeIndex int) int {
	edge := graph.Adj[from][edgeIndex]
	return edge.Cap - edge.Flow
}

// --------------------------------------------------------------------------------------|

func (graph *FlowGraph) maxFlow(source, sink int) int {
	totalFlow := 0

	for {
		parentVertex, parentEdgeIndex, found := graph.findAugmentingPath(source, sink)
		if !found {
			break
		}

		bottleneck := graph.findBottleneck(source, sink, parentVertex, parentEdgeIndex)
		graph.augmentFlow(source, sink, parentVertex, parentEdgeIndex, bottleneck)

		totalFlow += bottleneck
	}

	return totalFlow
}

//--------------------------------------------------------------------------------------|

func (graph *FlowGraph) findAugmentingPath(source, sink int) ([]int, []int, bool) {
	vertexCount := len(graph.Adj)
	parentVertex := make([]int, vertexCount)
	parentEdgeIndex := make([]int, vertexCount)

	for i := range parentVertex {
		parentVertex[i] = -1
		parentEdgeIndex[i] = -1
	}
	parentVertex[source] = source

	queue := list.New()
	queue.PushBack(source)

	for queue.Len() > 0 {
		current := queue.Remove(queue.Front()).(int)

		for edgeIndex, edge := range graph.Adj[current] {
			if graph.residualCapacity(current, edgeIndex) > 0 && parentVertex[edge.To] == -1 {
				parentVertex[edge.To] = current
				parentEdgeIndex[edge.To] = edgeIndex
				if edge.To == sink {
					return parentVertex, parentEdgeIndex, true
				}
				queue.PushBack(edge.To)
			}
		}
	}

	return parentVertex, parentEdgeIndex, false
}

//--------------------------------------------------------------------------------------|

func (graph *FlowGraph) findBottleneck(source, sink int, parentVertex, parentEdgeIndex []int) int {
	bottleneck := math.MaxInt32
	for v := sink; v != source; {
		u := parentVertex[v]
		edgeIndex := parentEdgeIndex[v]
		if residual := graph.residualCapacity(u, edgeIndex); residual < bottleneck {
			bottleneck = residual
		}
		v = u
	}
	return bottleneck
}

//--------------------------------------------------------------------------------------|

func (graph *FlowGraph) augmentFlow(source, sink int, parentVertex, parentEdgeIndex []int, bottleneck int) {
	for v := sink; v != source; {
		u := parentVertex[v]
		edgeIndex := parentEdgeIndex[v]

		graph.Adj[u][edgeIndex].Flow += bottleneck

		revIndex := graph.Adj[u][edgeIndex].Rev
		graph.Adj[v][revIndex].Flow -= bottleneck

		v = u
	}
}
