package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
)

//--------------------------------------------------------------------------------------|

const (
	TARGET    = "https://programforyou.ru"
	SERV_IP   = "127.0.0.1"
	SERV_PORT = uint16(8080)
)

//--------------------------------------------------------------------------------------|

type room struct {
	name string
	x, y int
}

//--------------------------------------------------------------------------------------|

type link struct {
	v1, v2 int
}

//--------------------------------------------------------------------------------------|

func proxy(w http.ResponseWriter, r *http.Request) {
	u, _ := url.Parse(TARGET)
	u.Path = r.URL.Path
	u.RawQuery = r.URL.RawQuery

	req, _ := http.NewRequest(r.Method, u.String(), r.Body)
	req.Header = r.Header.Clone()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	fmt.Fprintln(os.Stderr, resp.Header)

	ext := strings.ToLower(path.Ext(r.URL.Path))
	if ext == ".json" || ext == ".graph" {
		serveFakeFile(w, resp)
		return
	}

	for k, v := range resp.Header {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// --------------------------------------------------------------------------------------|

func serveFakeFile(w http.ResponseWriter, resp *http.Response) {
	fmt.Printf("serveFakeFile\n")
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}

	var data struct {
		Vertices []struct {
			X    int    `json:"x"`
			Y    int    `json:"y"`
			Name string `json:"name"`
		} `json:"vertices"`
		Edges []struct {
			Vertex1 int `json:"vertex1"`
			Vertex2 int `json:"vertex2"`
		} `json:"edges"`
	}

	err = json.Unmarshal(body, &data)
	if err == nil {
		maxLN := 0
		rooms := make([]room, len(data.Vertices))
		for i, v := range data.Vertices {
			rooms[i] = room{name: v.Name, x: v.X, y: v.Y}
			maxLN = max(maxLN, len([]rune(v.Name)))
		}

		links := make([]link, len(data.Edges))
		for i, e := range data.Edges {
			links[i] = link{v1: e.Vertex1, v2: e.Vertex2}
		}

		for i, r := range rooms {
			fmt.Printf("room[%3d] : {%*s} {%4d;%4d}\n", i, maxLN, r.name, r.x, r.y)
		}

		for i, link := range links {
			n1, n2 := rooms[link.v1].name, rooms[link.v2].name
			fmt.Printf("link[%3d] : {%*s}-{%*s}\n", i, maxLN, n1, maxLN, n2)
		}

		w.Header().Set("Content-Disposition", "attachment; filename=\"rawGraph.json\"")
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("good"))
		return
	}

	for k, v := range resp.Header {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

//--------------------------------------------------------------------------------------|

func main() {
	http.HandleFunc("/", proxy)
	addr := fmt.Sprintf("%s:%d", SERV_IP, SERV_PORT)

	fmt.Printf("server running {\033[38;2;255;0;128mhttp://%s\033[m}\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
