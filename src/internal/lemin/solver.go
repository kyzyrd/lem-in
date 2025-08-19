package lemin

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	markNodes(cln.rooms, cln.start, cln.end)

	marks := []string{
		"\033[1;38;2;255;255;255;48;2;;;mMARK_PIT_STOP\033[m",
		"\033[1;38;2;;;;48;2;255;255;255mMARK_HIGWAY\033[m",
		"\033[1;38;2;;;;48;2;3;165;241mMARK_CROSSROAD\033[m",
		"\033[1;38;2;;;;48;2;255;;128mMARK_TERMINAL\033[m",
		"\033[1;38;2;;;;48;2;255;255;mMARK_SE\033[m",
	}
	for _, room := range cln.rooms {
		fmt.Printf("room[%10s] mark %s\n", room.name, marks[room.mark])
	}

	if findBFS(cln.start, cln.end) == nil {
		return nil, fmt.Errorf("no solution exists")
	}

	calcEndSteps(&cln)

	paths := getAllPaths(&cln)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no terminal paths found")
	}

	bestPaths := choosePaths(paths, cln.numLems, &cln)

	lemsPerPath := assignLems2Paths(bestPaths, cln.numLems)

	solution := schedule(bestPaths, lemsPerPath)
	return solution, nil
}

//--------------------------------------------------------------------------------------|

func markNodes(rooms map[string]*node, start, end *node) {
	for _, room := range rooms {
		switch {
		case room == start || room == end:
			room.mark = MARK_SE
		case slices.Contains(start.neighbores, room) || slices.Contains(end.neighbores, room):
			room.mark = MARK_TERMINAL
		case len(room.neighbores) > 2:
			room.mark = MARK_CROSSROAD
		case len(room.neighbores) == 2:
			if slices.Contains(room.neighbores[0].neighbores, room.neighbores[1]) {
				room.mark = MARK_PIT_STOP
			} else {
				room.mark = MARK_HIGWAY
			}
		default:
			room.mark = MARK_PIT_STOP
		}
	}
}

//--------------------------------------------------------------------------------------|

func findBFS(start, end *node) []*node {
	if start == nil || end == nil {
		return nil
	}

	queue := []*node{start}
	visited := map[*node]bool{start: true}
	waysBack := make(map[*node]*node)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			return createPath(waysBack, start, end)
		}

		for _, ngbr := range current.neighbores {
			if !visited[ngbr] {
				visited[ngbr] = true
				waysBack[ngbr] = current
				queue = append(queue, ngbr)
			}
		}
	}

	return nil
}

//--------------------------------------------------------------------------------------|

func createPath(waysBack map[*node]*node, start, end *node) []*node {
	if start == nil || end == nil {
		return nil
	}

	path := []*node{}
	for current := end; current != start; current = waysBack[current] {
		path = append(path, current)
	}
	path = append(path, start)

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

//--------------------------------------------------------------------------------------|

func calcEndSteps(cln *colony) {
	for _, n := range cln.rooms {
		n.endStps = make(map[*node]int)
	}

	queue := []*node{cln.end}
	dist := map[*node]int{cln.end: 0}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, nb := range cur.neighbores {
			if _, ok := dist[nb]; !ok {
				dist[nb] = dist[cur] + 1
				queue = append(queue, nb)
			}
		}
	}

	for n, d := range dist {
		n.endStps[cln.end] = d
	}
}

//--------------------------------------------------------------------------------------|

func getAllPaths(cln *colony) [][]*node {
	start, end := cln.start, cln.end
	var paths [][]*node

	var dfs func(cur *node, path []*node)
	dfs = func(cur *node, path []*node) {
		path = append(path, cur)

		if cur == end {
			paths = append(paths, slices.Clone(path))
			return
		}

		for _, nb := range cur.neighbores {
			if !containsNode(path, nb) && (nb.mark == MARK_TERMINAL || nb.mark == MARK_HIGWAY || nb.mark == MARK_CROSSROAD || nb == end) {
				dfs(nb, path)
			}
		}
	}

	dfs(start, []*node{})
	return paths
}

//--------------------------------------------------------------------------------------|

func containsNode(path []*node, n *node) bool {
	for _, node := range path {
		if node == n {
			return true
		}
	}
	return false
}

//--------------------------------------------------------------------------------------|

func choosePaths(paths [][]*node, numLems int, cln *colony) [][]*node {
	if len(paths) == 0 {
		return nil
	}

	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	shortest := paths[0]
	shortestSteps := (len(shortest) - 1) + (numLems - 1)

	limit := endTermLimit(cln.end, paths)
	if limit <= 1 {
		return paths[:1]
	}

	var bestPaths [][]*node
	bestPaths = [][]*node{shortest}
	minSteps := shortestSteps

	for k := 2; k <= limit && k <= len(paths); k++ {
		candidate := paths[:k]
		steps := estimateParallel(candidate, numLems)
		if steps < minSteps {
			minSteps = steps
			bestPaths = candidate
		}
	}

	return bestPaths
}

//--------------------------------------------------------------------------------------|

func assignLems2Paths(paths [][]*node, numLems int) []int {
	numPaths := len(paths)
	lemsPerPath := make([]int, numPaths)

	if numPaths == 1 {
		lemsPerPath[0] = numLems
		return lemsPerPath
	}

	remaining := numLems

	lemsPerPath[0] = 1
	remaining--

	pathLen := make([]int, numPaths)
	for i, p := range paths {
		pathLen[i] = len(p) - 1
	}

	for remaining > 0 {
		minIdx := 0
		minVal := pathLen[0] + lemsPerPath[0]
		for i := 1; i < numPaths; i++ {
			val := pathLen[i] + lemsPerPath[i]
			if val < minVal {
				minIdx = i
				minVal = val
			}
		}
		lemsPerPath[minIdx]++
		remaining--
	}

	return lemsPerPath
}

//--------------------------------------------------------------------------------------|

func estimateParallel(paths [][]*node, numLems int) int {
	load := make([]int, len(paths))
	pathLen := make([]int, len(paths))
	for i, p := range paths {
		pathLen[i] = len(p) - 1
	}

	for lem := 0; lem < numLems; lem++ {
		minIdx := 0
		minVal := pathLen[0] + load[0]
		for i := 1; i < len(paths); i++ {
			val := pathLen[i] + load[i]
			if val < minVal {
				minIdx = i
				minVal = val
			}
		}
		load[minIdx]++
	}

	maxSteps := 0
	for i := range paths {
		s := pathLen[i] + (load[i] - 1)
		if s > maxSteps {
			maxSteps = s
		}
	}
	return maxSteps
}

//--------------------------------------------------------------------------------------|

func schedule(paths [][]*node, lemsPerPath []int) []string {
	var result []string
	nextID := 1
	numPaths := len(paths)
	pathQueues := make([][]*lemState, numPaths)

	for i, count := range lemsPerPath {
		for j := 0; j < count; j++ {
			lem := &lemState{
				id:   nextID,
				path: paths[i],
				pos:  1,
				last: paths[i][0],
			}
			pathQueues[i] = append(pathQueues[i], lem)
			nextID++
		}
	}

	totalLems := 0
	for _, c := range lemsPerPath {
		totalLems += c
	}

	finished := 0
	for finished < totalLems {
		moves := []string{}
		occupied := map[*node]*lemState{}

		for i := 0; i < numPaths; i++ {
			var newQueue []*lemState
			for _, lem := range pathQueues[i] {
				if lem.pos >= len(lem.path) {
					newQueue = append(newQueue, lem)
					continue
				}

				nextRoom := lem.path[lem.pos]

				if nextRoom != lem.path[0] && nextRoom != lem.path[len(lem.path)-1] {
					if occupied[nextRoom] != nil {
						newQueue = append(newQueue, lem)
						continue
					}
				}

				moves = append(moves, "L"+strconv.Itoa(lem.id)+"-"+nextRoom.name)
				occupied[nextRoom] = lem
				lem.last = nextRoom
				lem.pos++
				newQueue = append(newQueue, lem)
			}
			pathQueues[i] = newQueue
		}

		finished = 0
		for i := 0; i < numPaths; i++ {
			for _, lem := range pathQueues[i] {
				if lem.pos >= len(lem.path) {
					finished++
				}
			}
		}

		if len(moves) > 0 {
			result = append(result, strings.Join(moves, " "))
		}
	}

	return result
}

//--------------------------------------------------------------------------------------|

func endTermLimit(end *node, paths [][]*node) int {
	count := 0
	for _, nb := range end.neighbores {
		if nb.mark == MARK_TERMINAL {
			count++
		}
	}
	if count == 0 {
		count = 1
	}
	if count > len(paths) {
		count = len(paths)
	}
	return count
}
