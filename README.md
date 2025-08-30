# Lem-in

A Go implementation of the **Lem-in** problem: guide ants from a start room to an end room through a network of rooms and tunnels in the minimum number of steps.

---

## Features
- Parses and validates input (number of ants, rooms, tunnels).  
- Builds a graph of rooms with bidirectional tunnels.  
- Splits rooms into in/out rooms to enforce capacity constraints.  
- Uses **Dinic's Algorithm** for maximum flow and path extraction to find parallel routes.  
- Distributes ants across paths to minimize total steps.  
- Schedules ant movements step by step, avoiding collisions.  
- ANSI-colored debug output (optional).  
- **Interactive visualization of the graph and ant movement (Canvas + JavaScript).**

---

## Project Structure
```
lem-in/
├── src/
│   ├── cmd/
│   │   └── main.go            # Entry point: reads input and prints results
│   ├── internal/
│   │   ├── colony/            # Colony and Node definitions, input parsing
│   │   │   ├── colony.go
│   │   │   └── parser.go
│   │   ├── flow/              # Flow graph, path extraction, ant distribution
│   │   │   ├── graph.go
│   │   │   ├── graph_build.go
│   │   │   └── paths.go
│   │   ├── scheduler/         # Ant scheduling and movement simulation
│   │   │   └── scheduler.go
│   │   └── lemin.go           # Solve() entrypoint
│   ├── server/
│   │   ├── main.go            # Entry point: runs server for visualization   
│   │   └── static/            # Visualization frontend (served by Go server)
│   │       ├── app.js         # Visualization logic (canvas, animation, controls)
│   │       ├── index.css      # Layout and styles
│   │       └── index.html     # UI: file upload, buttons, canvas
│   └── examples/
│       └── example.txt        # Example input file
└── README.md                  # All necessary information
```

---

## Data Flow Diagram
```text
                +------------------+
                |   cmd/main.go    |
                |   (Entrypoint)   |
                +--------+---------+
                         |
                         v
                +------------------+
                |   lemin.Solve()  |
                +--------+---------+
                         |
           +-------------+---------------+
           |                             |
           v                             v
  +------------------+          +------------------+
  |   colony/parser  |          |     flow/        |
  |  - parseInput()  |          | - BuildFlowGraph |
  |  - validate      |          | - Dinic(s,t)     |
  +--------+---------+          | - extractPaths   |
           |                    +--------+---------+
           |                             |
           v                             v
  +------------------+          +------------------+
  |   Colony Struct  |          |  flow.Path slice |
  | - Nodes, Rooms   |          | - Ant routes     |
  +--------+---------+          +--------+---------+
           |                             |
           +--------------+--------------+
                          v
                 +------------------+
                 |   scheduler/     |
                 | - Schedule()     |
                 | - Tick()/Run()   |
                 +--------+---------+
                          |
                          v
                 +------------------+
                 |   Output Moves   |
                 +------------------+
```

## Visualization

The project includes an **interactive web UI** for visualizing the graph and ant movement:

- Runs as an HTTP server on [http://localhost:8080](http://localhost:8080).  
- Upload an input file (`lem-in` format) and click **Init**.  
- The graph is rendered with rooms (yellow = start/end).  
- Ants are animated step by step across tunnels.  
- Controls:  
  - **Init** → load and solve input.  
  - **Play** → automatic animation.  
  - **Next / Prev** → step through moves manually.  
  - **Step counter** shows current progress.

Example UI (Canvas + JavaScript):

```
+--------------------------------------------------+
| [Choose File] [Init] [Prev] [Next] [Play]        |
| Step: 3 / 10                                     |
|                                                  |
|   (Graph with rooms, tunnels, and moving ants)   |
+--------------------------------------------------+
```

---

## Usage

Run directly with an input file:
```bash
cd src
go run ./cmd/main.go ./examples/example.txt
```

Or build and execute:
```bash
go build -o lem-in ./cmd
./lem-in ./examples/example.txt
```

To start the **visualization server**:
```bash
cd src/server
go run ./main.go
```
Then open [http://localhost:8080](http://localhost:8080) in a browser.

---

## Input Format
1. **Number of ants**: first line, positive integer.  
2. **Rooms:** `name x y` (e.g., `Room1 0 0`).  
3. **Markers:**  
   - `##start` → the next room is the start.  
   - `##end` → the next room is the end.  
4. **Links:** `room1-room2` (e.g., `Room1-Room2`).  
5. **Comments:** lines beginning with `#` (ignored, except `##start`/`##end`).  
6. Empty lines are skipped.

---

## Example

**Input:**
```
3
##start
start 0 0
##end
end 2 0
room1 1 0
start-room1
room1-end
```

**Output:**
```
L1-room1 L2-room1 L3-room1  
L1-end L2-end L3-end
```

**Visualization:**  
Ants will appear as red dots moving step by step from `start` → `room1` → `end`.

---

## Requirements
- Go 1.21 or later  
- ANSI-compatible terminal (for debug)  
- Modern browser (for visualization, Canvas + JavaScript)

---

## Authors
- [afomin](https://github.com/lignigno)  
- [dkyzyr](https://github.com/kyzyrd)