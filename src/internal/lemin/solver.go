package lemin

import "fmt"

//--------------------------------------------------------------------------------------|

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

	// res := findAllPathsBFS(cln.start, cln.end)
	// "has solution": false,
	// "find all paths": false,
	// "shedule" : false

	return solution, nil
}

func markNodes(rooms map[string]*node, s, e *node) {

	s.mark, e.mark = MARK_SE, MARK_SE

	for _, ngbr := range s.neighbores {
		ngbr.mark = MARK_TERMINAL
	}
	for _, ngbr := range e.neighbores {
		ngbr.mark = MARK_TERMINAL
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

//--------------------------------------------------------------------------------------|

func findBFS(start, end *node) []*node {
	queue := make([]*node, 0)
	visited := make(map[*node]*node)
	waysBack := make(map[*node]*node)

	// set start
	visit(&queue, &visited, start)

	for len(queue) > 0 {
		cur := getNext(&queue)

		if cur == end {
			return createPath(waysBack, start, end)
		}

		for _, ngbr := range cur.neighbores {
			if notVisited(visited, ngbr) {
				visit(&queue, &visited, ngbr)
				waysBack[ngbr] = cur
			}
		}
	}

	return nil
}

//--------------------------------------------------------------------------------------|

func visit(queue *[]*node, visited *map[*node]*node, next *node) {
	*queue = append(*queue, next)
	if _, ok := (*visited)[next]; !ok {
		(*visited)[next] = next
	}
}

//--------------------------------------------------------------------------------------|

func getNext(queue *[]*node) *node {
	next := (*queue)[0]
	*queue = (*queue)[1:]

	return next
}

//--------------------------------------------------------------------------------------|

func createPath(waysBack map[*node]*node, start, end *node) []*node {
	path := make([]*node, 0)

	for cur := end; cur != start; cur = waysBack[cur] {
		path = append([]*node{cur}, path...)
	}
	path = append([]*node{start}, path...)

	return path
}

//--------------------------------------------------------------------------------------|

func notVisited(visited map[*node]*node, who *node) bool {
	_, res := visited[who]

	return res
}
