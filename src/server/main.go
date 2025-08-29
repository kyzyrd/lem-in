package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	lemin "lem-in/internal"
	"lem-in/internal/colony"
)

//--------------------------------------------------------------------------------------|

type GraphResponse struct {
	Rooms    []*colony.Node `json:"rooms"`
	Links    [][2]string    `json:"links"`
	AntMoves []string       `json:"ant_moves"`
	Start    string         `json:"start"`
	End      string         `json:"end"`
}

//--------------------------------------------------------------------------------------|

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSONError(w, err, http.StatusBadRequest)
		return
	}

	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeJSONError(w, err, http.StatusBadRequest)
		return
	}

	moves, err := lemin.Solve(string(data))
	if err != nil {
		writeJSONError(w, err, http.StatusBadRequest)
		return
	}

	col, err := colony.ParseInput(string(data))
	if err != nil {
		writeJSONError(w, err, http.StatusBadRequest)
		return
	}

	var links [][2]string
	seen := make(map[string]bool)
	for _, node := range col.Rooms {
		for _, n := range node.Neighbors {
			key := node.Name + "-" + n.Name
			rev := n.Name + "-" + node.Name
			if !seen[key] && !seen[rev] {
				links = append(links, [2]string{node.Name, n.Name})
				seen[key] = true
			}
		}
	}

	resp := GraphResponse{
		Rooms:    collectNodes(col),
		Links:    links,
		AntMoves: moves,
		Start:    col.Start.Name,
		End:      col.End.Name,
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

func writeJSONError(w http.ResponseWriter, err error, code int) {
	log.Printf("error %d: %v\n", code, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(map[string]string{"error": err.Error()})
}

//--------------------------------------------------------------------------------------|

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/api/run", handleRun)

	log.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
