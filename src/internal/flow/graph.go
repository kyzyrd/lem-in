package flow

import "math"

//--------------------------------------------------------------------------------------|

type FlowEdge struct {
	To, Rev, Cap, Flow int
}

type FlowGraph struct {
	Adj [][]FlowEdge
}

type GraphIndex struct{ In, Out int }

//--------------------------------------------------------------------------------------|

func NewFlowGraph(vertices int) *FlowGraph {
	return &FlowGraph{Adj: make([][]FlowEdge, vertices)}
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) AddEdge(from, to, cap int) {
	g.Adj[from] = append(g.Adj[from], FlowEdge{To: to, Rev: len(g.Adj[to]), Cap: cap})
	g.Adj[to] = append(g.Adj[to], FlowEdge{To: from, Rev: len(g.Adj[from]) - 1, Cap: 0})
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) MaxFlow(source, sink int) int {
	total := 0
	for {
		parentV, parentE, found := g.findAugPath(source, sink)
		if !found {
			break
		}
		bottleneck := g.findBottleneck(source, sink, parentV, parentE)
		g.augment(source, sink, parentV, parentE, bottleneck)
		total += bottleneck
	}
	return total
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) findAugPath(source, sink int) ([]int, []int, bool) {
	vCount := len(g.Adj)
	parentV := make([]int, vCount)
	parentE := make([]int, vCount)
	for i := range parentV {
		parentV[i], parentE[i] = -1, -1
	}
	parentV[source] = source
	queue := []int{source}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for i, e := range g.Adj[cur] {
			if e.Cap-e.Flow > 0 && parentV[e.To] == -1 {
				parentV[e.To], parentE[e.To] = cur, i
				if e.To == sink {
					return parentV, parentE, true
				}
				queue = append(queue, e.To)
			}
		}
	}
	return nil, nil, false
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) findBottleneck(source, sink int, parentV, parentE []int) int {
	b := math.MaxInt32
	for v := sink; v != source; v = parentV[v] {
		u, idx := parentV[v], parentE[v]
		if res := g.Adj[u][idx].Cap - g.Adj[u][idx].Flow; res < b {
			b = res
		}
	}
	return b
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) augment(source, sink int, parentV, parentE []int, b int) {
	for v := sink; v != source; v = parentV[v] {
		u, idx := parentV[v], parentE[v]
		g.Adj[u][idx].Flow += b
		rev := g.Adj[u][idx].Rev
		g.Adj[v][rev].Flow -= b
	}
}
