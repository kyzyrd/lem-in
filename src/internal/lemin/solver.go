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

func Solve(input string) ([]string, error) {
	cln, err := parseInput(input)
	if err != nil {
		return nil, err
	}
	return trySolve(cln)
}

func trySolve(cln colony) ([]string, error) {
	markNodes(cln.rooms, cln.start, cln.end)

	if debugPrintMarks {
		printNodeMarks(cln)
	}

	if _, ok := bfsWaysBack(cln.start, cln.end); !ok {
		return nil, errors.New("no solution exists: end is unreachable from start")
	}

	paths := getAllPaths(&cln)
	if len(paths) == 0 {
		return nil, errors.New("no terminal paths found")
	}

	bestPaths := choosePaths(paths, cln.numLems, &cln)
	if len(bestPaths) == 0 {
		return nil, errors.New("no suitable path set chosen")
	}

	antsPerPath := distributeAnts(bestPaths, cln.numLems)

	s := Schedule(bestPaths, antsPerPath)
	solution := s.Run()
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

func pathSteps(p Path) int { return len(p) - 1 }

//--------------------------------------------------------------------------------------|

func pathMetrics(paths []Path) (ss []int, maxSS, La int) {
	ss = make([]int, len(paths))
	for i, p := range paths {
		ss[i] = pathSteps(p)
		if ss[i] > maxSS {
			maxSS = ss[i]
		}
	}
	for _, s := range ss {
		La += maxSS - s + 1
	}
	return
}

//--------------------------------------------------------------------------------------|

func choosePaths(paths []Path, numAnts int, cln *colony) []Path {
	if len(paths) == 0 {
		return nil
	}

	sort.Slice(paths, func(i, j int) bool {
		return pathSteps(paths[i]) < pathSteps(paths[j])
	})

	shortest := paths[0]
	shortestSteps := pathSteps(shortest) + (numAnts - 1)

	limit := terminalCapacity(cln.end, paths)
	if limit <= 1 {
		return []Path{shortest}
	}

	best := []Path{shortest}
	minSteps := shortestSteps

	for k := 2; k <= limit && k <= len(paths); k++ {
		candidate := paths[:k]
		steps := estimateSteps(candidate, numAnts)
		if steps < minSteps {
			minSteps = steps
			best = candidate
		}
	}
	return best
}

//--------------------------------------------------------------------------------------|

func estimateSteps(paths []Path, numAnts int) int {
	ss, maxSS, La := pathMetrics(paths)

	if len(paths) == 1 {
		return ss[0] + (numAnts - 1)
	}

	numPaths := len(paths)
	return maxSS + (numAnts-La+numPaths-1)/numPaths
}

//--------------------------------------------------------------------------------------|

func distributeAnts(paths []Path, numAnts int) []int {
	num := len(paths)
	if num == 1 {
		return []int{numAnts}
	}

	ss, maxSS, _ := pathMetrics(paths)

	ants := make([]int, num)
	assigned := 0

	for i, s := range ss {
		adv := maxSS - s
		ants[i] = adv
		assigned += adv
	}

	remaining := numAnts - assigned
	for i := 0; remaining > 0; i = (i + 1) % num {
		ants[i]++
		remaining--
	}
	return ants
}

//--------------------------------------------------------------------------------------|

func Schedule(paths []Path, antsPerPath []int) *Scheduler {
	numPaths := len(paths)
	queues := make([][]*lem, numPaths)

	nextID := AntID(1)
	total := 0
	for i, onPath := range antsPerPath {
		total += onPath
		for j := 0; j < onPath; j++ {
			queues[i] = append(queues[i], &lem{
				id:   nextID,
				path: paths[i],
				pos:  1,
				last: paths[i][0],
			})
			nextID++
		}
	}

	return &Scheduler{
		paths:  paths,
		queues: queues,
		total:  total,
	}
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) Run() []string {
	var result []string
	finished := 0

	for finished < s.total {
		moves, fin := s.tick()
		finished = fin
		if len(moves) > 0 {
			result = append(result, formatMoves(moves))
		}
	}
	return result
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) tick() (moves []string, finished int) {
	numPaths := len(s.paths)

	occupiedRooms := make(map[*node]bool)
	occupiedEdges := make(map[[2]*node]bool)
	var accepted []intent

	for pi := 0; pi < numPaths; pi++ {
		path := s.paths[pi]
		newQueue := make([]*lem, 0, len(s.queues[pi]))

		for _, ant := range s.queues[pi] {
			if ant.pos >= len(ant.path) {
				newQueue = append(newQueue, ant)
				continue
			}

			nextRoom := ant.path[ant.pos]
			e := [2]*node{ant.last, nextRoom}

			if nextRoom != path[0] && nextRoom != path[len(path)-1] {
				if occupiedRooms[nextRoom] {
					newQueue = append(newQueue, ant)
					continue
				}
			}

			if occupiedEdges[e] {
				newQueue = append(newQueue, ant)
				continue
			}

			if nextRoom != path[0] && nextRoom != path[len(path)-1] {
				occupiedRooms[nextRoom] = true
			}
			occupiedEdges[e] = true
			accepted = append(accepted, intent{
				ant:     ant,
				next:    nextRoom,
				edge:    e,
				pathIdx: pi,
			})

			newQueue = append(newQueue, ant)
		}

		s.queues[pi] = newQueue
	}

	for _, it := range accepted {
		it.ant.last = it.next
		it.ant.pos++
		moves = append(moves, "L"+strconv.Itoa(int(it.ant.id))+"-"+it.next.name)
	}

	finished = 0
	for pi := 0; pi < numPaths; pi++ {
		for _, ant := range s.queues[pi] {
			if ant.pos >= len(ant.path) {
				finished++
			}
		}
	}

	return moves, finished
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
