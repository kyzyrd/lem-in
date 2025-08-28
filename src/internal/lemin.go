package lemin

import (
	"errors"
	"lem-in/internal/colony"
	"lem-in/internal/flow"
	"lem-in/internal/scheduler"
	"lem-in/internal/utils"
)

//--------------------------------------------------------------------------------------|

func Solve(input string) ([]string, error) {
	cln, err := colony.ParseInput(input)
	if err != nil {
		return nil, err
	}
	utils.PrintColony(cln)

	return trySolve(cln)
}

//--------------------------------------------------------------------------------------|

func trySolve(cln colony.Colony) ([]string, error) {
	graph, indices, source, sink := flow.BuildFlowGraph(&cln)
	graph.MaxFlow(source, sink)
	paths := flow.GetPaths(graph, indices, cln.Start, cln.End)
	if len(paths) == 0 {
		return nil, errors.New("ERROR: no solution")
	}
	antsPerPath := flow.DistributeAnts(paths, cln.NumAnts)
	sched := scheduler.Schedule(paths, antsPerPath)
	return sched.Run(), nil
}
