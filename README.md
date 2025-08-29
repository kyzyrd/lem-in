# Lem-in

A Go implementation of the **Lem-in** problem: guide ants from a start room to an end room through a network of rooms and tunnels in the minimum number of steps.

---

## Features
- Parses and validates input (number of ants, rooms, tunnels).  
- Builds a graph of rooms with bidirectional tunnels.  
- Splits rooms into in/out nodes to enforce capacity constraints.  
- Uses **maximum flow** and path extraction to find parallel routes.  
- Distributes ants across paths to minimize total steps.  
- Schedules ant movements step by step, avoiding collisions.  
- ANSI-colored debug output (optional).  

---

## Project Structure
```
lem-in/
├── cmd/
│   └── main.go            # Entry point: reads input and prints results
├── internal/
│   ├── colony/            # Colony and Node definitions, input parsing
│   │   ├── colony.go
│   │   └── parser.go
│   ├── flow/              # Flow graph, path extraction, ant distribution
│   │   ├── graph.go
│   │   ├── graph_build.go
│   │   └── paths.go
│   ├── scheduler/         # Ant scheduling and movement simulation
│   │   └── scheduler.go
│   └── lemin.go           # Solve() entrypoint
└── examples/
    └── example.txt        # Example input file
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
  |  - validate      |          | - maxFlow        |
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

---

## Usage

Run directly with an input file:
```bash
cd src
go run cmd/main.go examples/example.txt
```

Or build and execute:
```bash
go build -o lem-in ./cmd
./lem-in examples/example.txt
```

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

---

## Requirements
- Go 1.21 or later  
- ANSI-compatible terminal (for colored debug output)  

---

## Notes
- Ensures input validity: unique rooms, valid coordinates, fully connected graph.  
- Optimized for **parallel ant movement** using flow-based path extraction.  

---

## Authors
- afomin  
- dkyzyr