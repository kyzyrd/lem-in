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

func (g *FlowGraph) Dinic(s, t int) int {
	flow := 0
	level := make([]int, len(g.Adj))
	for g.bfs(s, t, level) {
		ptr := make([]int, len(g.Adj))
		for {
			pushed := g.dfs(s, t, math.MaxInt32, level, ptr)
			if pushed == 0 {
				break
			}
			flow += pushed
		}
	}
	return flow
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) bfs(s, t int, level []int) bool {
	for i := range level {
		level[i] = -1
	}
	queue := []int{s}
	level[s] = 0
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, e := range g.Adj[v] {
			if e.Cap-e.Flow > 0 && level[e.To] == -1 {
				level[e.To] = level[v] + 1
				queue = append(queue, e.To)
			}
		}
	}
	return level[t] != -1
}

//--------------------------------------------------------------------------------------|

func (g *FlowGraph) dfs(v, t, pushed int, level []int, ptr []int) int {
	if v == t {
		return pushed
	}
	for ; ptr[v] < len(g.Adj[v]); ptr[v]++ {
		i := ptr[v]
		e := &g.Adj[v][i]
		if e.Cap-e.Flow > 0 && level[e.To] == level[v]+1 {
			tr := g.dfs(e.To, t, min(pushed, e.Cap-e.Flow), level, ptr)
			if tr > 0 {
				e.Flow += tr
				g.Adj[e.To][e.Rev].Flow -= tr
				return tr
			}
		}
	}
	return 0
}

//--------------------------------------------------------------------------------------|

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
