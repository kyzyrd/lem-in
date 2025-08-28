package lemin

import (
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

type AntID int
type Path []*node

type Ant struct {
	id   AntID
	path Path
	pos  int
}

type Scheduler struct {
	paths    []Path
	queues   [][]*Ant
	total    int
	finished int
}

//--------------------------------------------------------------------------------------|

func schedule(paths []Path, antsPerPath []int) *Scheduler {
	queues := make([][]*Ant, len(paths))
	nextAntID := AntID(1)
	totalAnts := 0

	for i, count := range antsPerPath {
		totalAnts += count
		for j := 0; j < count; j++ {
			queues[i] = append(queues[i], &Ant{
				id:   nextAntID,
				path: paths[i],
				pos:  0,
			})
			nextAntID++
		}
	}

	return &Scheduler{paths: paths, queues: queues, total: totalAnts}
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) tick() []string {
	var moves []string
	occupied := s.releaseOccupied()

	for pathIndex, path := range s.paths {
		newQueue := make([]*Ant, 0, len(s.queues[pathIndex]))
		launched := false

		for _, ant := range s.queues[pathIndex] {
			move, progressed := s.processAnt(ant, path, occupied, &launched)
			if progressed {
				moves = append(moves, move)
			}
			newQueue = append(newQueue, ant)
		}

		s.queues[pathIndex] = newQueue
	}

	return moves
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) releaseOccupied() map[*node]bool {
	occupied := make(map[*node]bool)

	for pathIndex := range s.paths {
		for _, ant := range s.queues[pathIndex] {
			if ant.pos > 0 && ant.pos < len(ant.path)-1 {
				occupied[ant.path[ant.pos]] = false
			}
		}
	}

	return occupied
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) processAnt(
	ant *Ant,
	path Path,
	occupied map[*node]bool,
	launched *bool,
) (string, bool) {
	if ant.pos == 0 && !*launched {
		return s.tryLaunchAnt(ant, path, occupied, launched)
	}

	if ant.pos > 0 && ant.pos < len(path)-1 {
		return s.tryAdvanceAnt(ant, path, occupied)
	}

	return "", false
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) tryLaunchAnt(
	ant *Ant,
	path Path,
	occupied map[*node]bool,
	launched *bool,
) (string, bool) {
	nextRoom := path[1]
	if !occupied[nextRoom] {
		ant.pos = 1
		occupied[nextRoom] = true
		*launched = true
		return formatMove(ant.id, nextRoom.name), true
	}
	return "", false
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) tryAdvanceAnt(
	ant *Ant,
	path Path,
	occupied map[*node]bool,
) (string, bool) {
	nextRoom := path[ant.pos+1]

	if nextRoom == path[len(path)-1] {
		ant.pos++
		s.finished++
		return formatMove(ant.id, nextRoom.name), true
	}

	if !occupied[nextRoom] {
		ant.pos++
		occupied[nextRoom] = true
		return formatMove(ant.id, nextRoom.name), true
	}

	return "", false
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) run() []string {
	var result []string
	for s.finished < s.total {
		moves := s.tick()
		if len(moves) > 0 {
			result = append(result, formatMoves(moves))
		}
	}
	return result
}

//--------------------------------------------------------------------------------------|

func formatMove(id AntID, roomName string) string {
	return "L" + strconv.Itoa(int(id)) + "-" + roomName
}

//--------------------------------------------------------------------------------------|

func formatMoves(moves []string) string {
	var builder strings.Builder
	for i, move := range moves {
		if i > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(move)
	}
	return builder.String()
}
