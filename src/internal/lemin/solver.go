package lemin

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

const debugPrintMarks = true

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
	markNodes(cln.rooms, cln.start, cln.end)

	if debugPrintMarks {
		printNodeMarks(cln)
	}

	if _, ok := bfsWaysBack(cln.start, cln.end); !ok {
		return nil, errors.New("no solution exists: end is unreachable from start")
	}

	calcEndSteps(&cln)

	paths := getAllPaths(&cln)
	if len(paths) == 0 {
		return nil, errors.New("no terminal paths found")
	}

	bestPaths := choosePaths(paths, cln.numLems, &cln)
	if len(bestPaths) == 0 {
		return nil, errors.New("no suitable path set chosen")
	}

	antsPerPath := putAnts2Paths(bestPaths, cln.numLems)

	solution := schedule(bestPaths, antsPerPath)
	return solution, nil
}

//--------------------------------------------------------------------------------------|

func printNodeMarks(cln colony) {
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
	fmt.Println()
}

//--------------------------------------------------------------------------------------|

func markNodes(rooms map[string]*node, start, end *node) {
	for _, room := range rooms {
		switch {
		case room == start || room == end:
			room.mark = MARK_SE
		case containsNode(room.neighbores, start) || containsNode(room.neighbores, end):
			room.mark = MARK_TERMINAL
		case len(room.neighbores) > 2:
			room.mark = MARK_CROSSROAD
		case len(room.neighbores) == 2:
			a, b := room.neighbores[0], room.neighbores[1]
			if containsNode(a.neighbores, b) {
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

func containsNode(list []*node, target *node) bool {
	for _, n := range list {
		if n == target {
			return true
		}
	}
	return false
}

//--------------------------------------------------------------------------------------|

func bfsWaysBack(start, end *node) (map[*node]*node, bool) {
	if start == nil || end == nil {
		return nil, false
	}

	queue := []*node{start}
	visited := map[*node]bool{start: true}
	parent := make(map[*node]*node)

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		if currentNode == end {
			return parent, true
		}

		for _, neighbor := range currentNode.neighbores {
			if !visited[neighbor] {
				visited[neighbor] = true
				parent[neighbor] = currentNode
				queue = append(queue, neighbor)
			}
		}
	}
	return parent, false
}

//--------------------------------------------------------------------------------------|

func calcEndSteps(cln *colony) {
	for _, nd := range cln.rooms {
		nd.endStps = make(map[*node]int)
	}

	queue := []*node{cln.end}
	distance := map[*node]int{cln.end: 0}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range current.neighbores {
			if _, ok := distance[neighbor]; !ok {
				distance[neighbor] = distance[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	for nd, dist := range distance {
		nd.endStps[cln.end] = dist
	}
}

//--------------------------------------------------------------------------------------|

func getAllPaths(cln *colony) []Path {
	start, end := cln.start, cln.end
	var paths []Path

	visited := make(map[*node]bool)

	var dfs func(current *node, accumulator Path)
	dfs = func(current *node, accumulator Path) {
		visited[current] = true
		accumulator = append(accumulator, current)

		if current == end {
			cp := make(Path, len(accumulator))
			copy(cp, accumulator)
			paths = append(paths, cp)
			visited[current] = false
			return
		}

		for _, neighbor := range current.neighbores {
			if visited[neighbor] {
				continue
			}
			if neighbor == end ||
				neighbor.mark == MARK_TERMINAL ||
				neighbor.mark == MARK_HIGWAY ||
				neighbor.mark == MARK_CROSSROAD {
				dfs(neighbor, accumulator)
			}
		}

		visited[current] = false
	}

	dfs(start, Path{})
	return paths
}

//--------------------------------------------------------------------------------------|

func choosePaths(paths []Path, numAnts int, cln *colony) []Path {
	if len(paths) == 0 {
		return nil
	}

	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	shortest := paths[0]
	shortestSteps := (len(shortest) - 1) + (numAnts - 1)

	limit := terminalCapacity(cln.end, paths)
	if limit <= 1 {
		return paths[:1]
	}

	best := []Path{shortest}
	minSteps := shortestSteps

	for k := 2; k <= limit && k <= len(paths); k++ {
		candidate := paths[:k]
		steps := estimateParallel(candidate, numAnts)
		if steps < minSteps {
			minSteps = steps
			best = candidate
		}
	}

	return best
}

//--------------------------------------------------------------------------------------|

func putAnts2Paths(paths []Path, numAnts int) []int {
	num := len(paths)
	antsPerPath := make([]int, num)

	if num == 1 {
		antsPerPath[0] = numAnts
		return antsPerPath
	}

	remaining := numAnts

	antsPerPath[0] = 1
	remaining--

	pathLen := make([]int, num)
	for i, p := range paths {
		pathLen[i] = len(p) - 1
	}

	for remaining > 0 {
		minIdx := 0
		minVal := pathLen[0] + antsPerPath[0]
		for i := 1; i < num; i++ {
			val := pathLen[i] + antsPerPath[i]
			if val < minVal {
				minIdx = i
				minVal = val
			}
		}
		antsPerPath[minIdx]++
		remaining--
	}

	return antsPerPath
}

//--------------------------------------------------------------------------------------|

func estimateParallel(paths []Path, numAnts int) int {
	load := make([]int, len(paths))
	pathLen := make([]int, len(paths))
	for i, path := range paths {
		pathLen[i] = len(path) - 1
	}

	for ants := 0; ants < numAnts; ants++ {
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
		steps := pathLen[i] + (load[i] - 1)
		if steps > maxSteps {
			maxSteps = steps
		}
	}
	return maxSteps
}

//--------------------------------------------------------------------------------------|

func schedule(paths []Path, antsPerPath []int) []string {
	queues := initQueues(paths, antsPerPath)
	totalAnts := 0
	for _, antsOnPath := range antsPerPath {
		totalAnts += antsOnPath
	}

	var result []string
	finished := 0

	for finished < totalAnts {
		moves, finishedNow := tickMove(paths, queues)
		finished = finishedNow

		if len(moves) > 0 {
			result = append(result, formatMoves(moves))
		}
	}

	return result
}

//--------------------------------------------------------------------------------------|

func initQueues(paths []Path, antsPerPath []int) [][]*lemState {
	nextID := AntID(1)
	numPaths := len(paths)
	queues := make([][]*lemState, numPaths)

	for i, antsOnPath := range antsPerPath {
		for j := 0; j < antsOnPath; j++ {
			queues[i] = append(queues[i], &lemState{
				id:   nextID,
				path: paths[i],
				pos:  1,
				last: paths[i][0],
			})
			nextID++
		}
	}

	return queues
}

//--------------------------------------------------------------------------------------|

func tickMove(paths []Path, queues [][]*lemState) (moves []string, finished int) {
	numPaths := len(paths)
	occupiedRooms := make(map[*node]*lemState)
	occupiedEdges := make(map[[2]*node]bool)

	defer func() {
		finished = 0
		for i := 0; i < numPaths; i++ {
			for _, ant := range queues[i] {
				if ant.pos >= len(ant.path) {
					finished++
				}
			}
		}
	}()

	for i := 0; i < numPaths; i++ {
		var newQueue []*lemState

		for _, ant := range queues[i] {
			if ant.pos >= len(ant.path) {
				newQueue = append(newQueue, ant)
				continue
			}

			nextRoom := ant.path[ant.pos]
			edge := [2]*node{ant.last, nextRoom}

			if nextRoom != ant.path[0] && nextRoom != ant.path[len(ant.path)-1] {
				if _, busy := occupiedRooms[nextRoom]; busy {
					newQueue = append(newQueue, ant)
					continue
				}
			}

			if occupiedEdges[edge] {
				newQueue = append(newQueue, ant)
				continue
			}

			moves = append(moves, "L"+strconv.Itoa(int(ant.id))+"-"+nextRoom.name)
			occupiedRooms[nextRoom] = ant
			occupiedEdges[edge] = true
			ant.last = nextRoom
			ant.pos++
			newQueue = append(newQueue, ant)
		}

		queues[i] = newQueue
	}

	return moves, 0
}

//--------------------------------------------------------------------------------------|

func formatMoves(moves []string) string {
	var build strings.Builder
	for i, move := range moves {
		if i > 0 {
			build.WriteByte(' ')
		}
		build.WriteString(move)
	}
	return build.String()
}

//--------------------------------------------------------------------------------------|

func terminalCapacity(end *node, paths []Path) int {
	count := 0
	for _, neighbor := range end.neighbores {
		if neighbor.mark == MARK_TERMINAL {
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
