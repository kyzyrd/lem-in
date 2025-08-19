package lemin

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//------------------------------------------------------------------------------|

type lemState struct {
	id   int
	path []*node
	pos  int
}

//------------------------------------------------------------------------------|

func trySolve(cln colony) ([]string, error) {
	var solution []string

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

	if !hasSolution(cln.start, cln.end) {
		return nil, fmt.Errorf("no solution")
	}

	paths := findAllPaths(cln.start, cln.end, cln.rooms)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no paths found")
	}

	solution = schedule(cln, cln.numLems)
	return solution, nil
}

//------------------------------------------------------------------------------|

func markNodes(rooms map[string]*node, s, e *node) {
	s.mark, e.mark = MARK_SE, MARK_SE

	for _, ngbr := range s.neighbores {
		if ngbr != e {
			ngbr.mark = MARK_TERMINAL
		}
	}
	for _, ngbr := range e.neighbores {
		if ngbr != s {
			ngbr.mark = MARK_TERMINAL
		}
	}

	for _, room := range rooms {
		if room.mark != MARK_PIT_STOP {
			continue
		}
		if len(room.neighbores) > 2 {
			room.mark = MARK_CROSSROAD
		} else if len(room.neighbores) == 2 {
			room.mark = MARK_HIGWAY
			left := room.neighbores[0]
			right := room.neighbores[1]
			for _, leftNgbr := range left.neighbores {
				if leftNgbr == right {
					room.mark = MARK_PIT_STOP
					break
				}
			}
		}
	}
}

//------------------------------------------------------------------------------|

func bfs(start, end *node, allowPitStops bool) []*node {
	queue := [][]*node{{start}}
	visited := map[*node]bool{start: true}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		last := path[len(path)-1]

		if last == end {
			return path
		}
		for _, nb := range last.neighbores {
			if visited[nb] {
				continue
			}
			if !allowPitStops && nb.mark == MARK_PIT_STOP {
				continue
			}
			visited[nb] = true
			newPath := append([]*node{}, path...)
			newPath = append(newPath, nb)
			queue = append(queue, newPath)
		}
	}
	return nil
}

//------------------------------------------------------------------------------|

func hasSolution(start, end *node) bool {
	return bfs(start, end, true) != nil
}

//------------------------------------------------------------------------------|

func findAllPaths(start, end *node, rooms map[string]*node) [][]*node {
	var paths [][]*node

	backup := make(map[*node][]*node)
	for _, r := range rooms {
		backup[r] = append([]*node{}, r.neighbores...)
	}

	for {
		path := bfs(start, end, true)
		if path == nil {
			break
		}
		paths = append(paths, path)

		for i := 1; i < len(path)-1; i++ {
			rm := path[i]
			for _, nb := range rm.neighbores {
				nb.neighbores = removeNeighbor(nb.neighbores, rm)
			}
			rm.neighbores = nil
		}
	}

	for r, ngbrs := range backup {
		r.neighbores = ngbrs
	}

	return paths
}

//------------------------------------------------------------------------------|

func collectTerminalPaths(start, end *node) [][]*node {
	var paths [][]*node
	for _, nb := range start.neighbores {
		if nb.mark == MARK_TERMINAL {
			if path := bfs(nb, end, false); path != nil {
				paths = append(paths, append([]*node{start}, path...))
			}
		}
	}
	return paths
}

//------------------------------------------------------------------------------|

func removeNeighbor(slice []*node, target *node) []*node {
	var res []*node
	for _, n := range slice {
		if n != target {
			res = append(res, n)
		}
	}
	return res
}

//------------------------------------------------------------------------------|

func schedule(cln colony, numLems int) []string {
	paths := collectTerminalPaths(cln.start, cln.end)
	if len(paths) == 0 {
		return nil
	}
	best := choosePaths(paths, numLems, cln.end)
	return simulate(best, numLems, cln.end)
}

//------------------------------------------------------------------------------|

func choosePaths(paths [][]*node, numLems int, end *node) [][]*node {
	if len(paths) == 0 {
		return nil
	}
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	shortest := paths[0]
	limit := endTermLimit(end, paths)
	if limit <= 1 {
		return paths[:1]
	}

	parallel := paths[:limit]

	stepsSingle := (len(shortest) - 1) + (numLems - 1)
	stepsMulti := estimateParallel(parallel, numLems)

	if stepsMulti < stepsSingle {
		return parallel
	}
	return paths[:1]
}

//------------------------------------------------------------------------------|

func endTermLimit(end *node, paths [][]*node) int {
	count := 0
	for _, nb := range end.neighbores {
		if nb.mark == MARK_TERMINAL {
			count++
		}
	}
	if count > len(paths) {
		count = len(paths)
	}
	return count
}

//------------------------------------------------------------------------------|

func estimateParallel(paths [][]*node, numLems int) int {
	load := make([]int, len(paths))
	for ant := 0; ant < numLems; ant++ {
		idx := ant % len(paths)
		load[idx]++
	}
	maxTurns := 0
	for i, p := range paths {
		turns := (len(p) - 1) + (load[i] - 1)
		if turns > maxTurns {
			maxTurns = turns
		}
	}
	return maxTurns
}

//------------------------------------------------------------------------------|

func simulate(paths [][]*node, numLems int, end *node) []string {
	var result []string
	var lems []*lemState
	nextID, finished := 1, 0
	limit := endTermLimit(end, paths)

	for finished < numLems {
		var moves []string

		newMoves, stillOnTheMove, done := moveLems(lems)
		moves = append(moves, newMoves...)
		lems = stillOnTheMove
		finished += done

		if nextID <= numLems {
			parallel := min(limit, numLems-nextID+1)
			for i := 0; i < parallel && nextID <= numLems; i++ {
				pathIdx := i % len(paths)
				lem := &lemState{
					id:   nextID,
					path: paths[pathIdx],
					pos:  0,
				}
				lems = append(lems, lem)

				if len(lem.path) == 1 {
					finished++
				} else {
					lem.pos++
					moves = append(moves, formatMove(lem))
				}
				nextID++
			}
		}

		if len(moves) > 0 {
			result = append(result, strings.Join(moves, " "))
		}
	}
	fmt.Printf("Step: finished=%d, nextID=%d, lems=%v\n", finished, nextID, len(lems))

	return result
}

//------------------------------------------------------------------------------|

func moveLems(lems []*lemState) ([]string, []*lemState, int) {
	var moves []string
	var stillMoving []*lemState
	done := 0

	for _, lem := range lems {
		if lem.pos >= len(lem.path)-1 {
			done++
			continue
		}

		lem.pos++
		moves = append(moves, formatMove(lem))

		if lem.pos >= len(lem.path)-1 {
			done++
		} else {
			stillMoving = append(stillMoving, lem)
		}
	}

	return moves, stillMoving, done
}

//------------------------------------------------------------------------------|

func formatMove(a *lemState) string {
	return "L" + strconv.Itoa(a.id) + "-" + a.path[a.pos].name
}

//------------------------------------------------------------------------------|

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
