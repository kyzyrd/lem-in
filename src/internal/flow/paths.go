package flow

import "lem-in/internal/colony"

//--------------------------------------------------------------------------------------|

type Path []*colony.Node

//--------------------------------------------------------------------------------------|

func GetPaths(g *FlowGraph, indices map[*colony.Node]GraphIndex, start, end *colony.Node) []Path {
	vertexToNode := make(map[int]*colony.Node)
	for n, idx := range indices {
		vertexToNode[idx.In] = n
		vertexToNode[idx.Out] = n
	}

	var paths []Path
	source, sink := indices[start].Out, indices[end].In

	for {
		pv := []int{source}
		cur := source
		for cur != sink {
			next := -1
			for i := range g.Adj[cur] {
				e := &g.Adj[cur][i]
				if e.Flow > 0 {
					next = e.To
					e.Flow--
					g.Adj[next][e.Rev].Flow++
					break
				}
			}
			if next == -1 {
				pv = nil
				break
			}
			pv = append(pv, next)
			cur = next
		}
		if pv == nil {
			break
		}
		seen := map[*colony.Node]bool{}
		var path Path
		for _, v := range pv {
			if n, ok := vertexToNode[v]; ok && !seen[n] {
				path = append(path, n)
				seen[n] = true
			}
		}
		if len(path) > 1 && path[0] == start && path[len(path)-1] == end {
			paths = append(paths, path)
		}
	}
	return paths
}

//--------------------------------------------------------------------------------------|

func DistributeAnts(paths []Path, num int) []int {
	n := len(paths)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return []int{num}
	}
	lens := make([]int, n)
	for i, p := range paths {
		lens[i] = len(p) - 1
	}
	score := make([]int, n)
	copy(score, lens)
	ants := make([]int, n)
	for rem := num; rem > 0; rem-- {
		best := 0
		for i := 1; i < n; i++ {
			if score[i] < score[best] {
				best = i
			}
		}
		ants[best]++
		score[best]++
	}
	return ants
}
