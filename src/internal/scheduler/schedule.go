package scheduler

import (
	"lem-in/internal/colony"
	"lem-in/internal/flow"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

type AntID int

func (id AntID) String() string {
	return strconv.Itoa(int(id))
}

type Ant struct {
	id   AntID
	path flow.Path
	pos  int
}

type Scheduler struct {
	paths    []flow.Path
	queues   [][]*Ant
	total    int
	finished int
}

//--------------------------------------------------------------------------------------|

func Schedule(paths []flow.Path, antsPerPath []int) *Scheduler {
	queues := make([][]*Ant, len(paths))
	nextID := AntID(1)
	total := 0
	for i, c := range antsPerPath {
		total += c
		for j := 0; j < c; j++ {
			queues[i] = append(queues[i], &Ant{id: nextID, path: paths[i], pos: 0})
			nextID++
		}
	}
	return &Scheduler{paths: paths, queues: queues, total: total}
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) Tick() []string {
	moves := []string{}
	occupiedRooms := map[*colony.Node]bool{}
	occupiedTunnels := map[string]bool{}

	for pi, path := range s.paths {
		newQ := s.queues[pi][:0]
		for _, ant := range s.queues[pi] {
			if ant.pos >= len(path)-1 {
				continue
			}
			from, to := path[ant.pos], path[ant.pos+1]
			key := from.Name + "->" + to.Name
			if !occupiedTunnels[key] && (ant.pos+1 == len(path)-1 || !occupiedRooms[to]) {
				ant.pos++
				occupiedTunnels[key] = true
				if ant.pos < len(path)-1 {
					occupiedRooms[to] = true
				}
				moves = append(moves, "L"+ant.id.String()+"-"+to.Name)
				if ant.pos == len(path)-1 {
					s.finished++
					continue
				}
			}
			if ant.pos < len(path)-1 {
				newQ = append(newQ, ant)
			}
		}
		s.queues[pi] = newQ
	}
	return moves
}

//--------------------------------------------------------------------------------------|

func (s *Scheduler) Run() []string {
	var res []string
	for s.finished < s.total {
		moves := s.Tick()
		if len(moves) > 0 {
			res = append(res, strings.Join(moves, " "))
		}
	}
	return res
}
