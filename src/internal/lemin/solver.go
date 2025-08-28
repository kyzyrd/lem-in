package lemin

import (
	"errors"
)

//--------------------------------------------------------------------------------------|

func Solve(input string) ([]string, error) {
	cln, err := parseInput(input)
	if err != nil {
		return nil, err
	}
	return trySolve(cln)
}

//--------------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	if !bfsReachable(cln.start, cln.end) {
		return nil, errors.New("no solution: end unreachable from start")
	}

	flowGraph, nodeIndices, source, sink := buildFlowGraph(&cln)

	flowGraph.maxFlow(source, sink)

	paths := getPaths(flowGraph, nodeIndices, cln.start, cln.end)
	if len(paths) == 0 {
		return nil, errors.New("no parallel paths found")
	}

	antsPerPath := distributeAnts(paths, cln.numLems)
	scheduler := schedule(paths, antsPerPath)
	return scheduler.run(), nil
}

//--------------------------------------------------------------------------------------|

func bfsReachable(start, end *node) bool {
	if start == nil || end == nil {
		return false
	}
	queue := []*node{start}
	visited := map[*node]bool{start: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == end {
			return true
		}
		for _, neighbor := range current.neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	return false
}
