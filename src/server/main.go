package main

import (
	"encoding/json"
	"io"
	"net/http"

	lemin "lem-in/internal"
	"lem-in/internal/colony"
)

//--------------------------------------------------------------------------------------|

type GraphResponse struct {
	Rooms    []*colony.Node `json:"rooms"`
	Links    [][2]string    `json:"links"`
	AntMoves []string       `json:"ant_moves"`
}

//--------------------------------------------------------------------------------------|

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	moves, err := lemin.Solve(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	col, err := colony.ParseInput(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var links [][2]string
	for _, node := range col.Rooms {
		for _, n := range node.Neighbors {
			links = append(links, [2]string{node.Name, n.Name})
		}
	}

	resp := GraphResponse{
		Rooms:    collectNodes(col),
		Links:    links,
		AntMoves: moves,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

//--------------------------------------------------------------------------------------|

func collectNodes(cln colony.Colony) []*colony.Node {
	nodes := make([]*colony.Node, 0, len(cln.Rooms))
	for _, n := range cln.Rooms {
		nodes = append(nodes, n)
	}
	return nodes
}

//--------------------------------------------------------------------------------------|

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/api/run", handleRun)

	println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
