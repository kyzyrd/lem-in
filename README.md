# Lem-in

A Go implementation of the **Lem-in** problem: guiding ants from a start room to an end room through a graph of rooms and tunnels in the minimum number of steps.

---

## Features
- Parses and validates input (ants, rooms, tunnels).
- Builds a graph of rooms with bidirectional tunnels.
- Classifies rooms (start, end, terminal, crossroads, etc.).
- Uses **BFS** for connectivity checks and **DFS** for path discovery.
- Selects and balances optimal paths to minimize total steps.
- Simulates ant movements step by step, avoiding collisions.
- Provides ANSI-colored debug output.

---

## Project Structure
```
lem-in/
├── cmd/
│   └── main.go        # Entry point: reads input and prints results
└── internal/
    └── lemin/
        ├── lemin.go   # Core data structures (node, colony, lemState, etc.)
        ├── parser.go  # Input parsing, validation, and graph creation
        ├── solve.go   # Solver: BFS, DFS, optimization, scheduling
examples/
    └── example.txt    # Example input file
```

---

## Usage

Run with an input file:

```bash
go run cmd/main.go examples/example.txt
```

Or build and execute:

```bash
go build -o lem-in ./cmd
./lem-in examples/example.txt
```

---

## Input Format
- **Number of ants** (first line, positive integer).  
- **Rooms:** `name x y` (e.g. `Room1 0 0`).  
- **Markers:**  
  - `##start` → the next room is the start.  
  - `##end` → the next room is the end.  
- **Links:** `room1-room2` (e.g. `Room1-Room2`).  
- **Comments:** lines beginning with `#` (ignored, except `##start`/`##end`).  
- Empty lines are skipped.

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
3
##start
start 0 0
##end
end 2 0
room1 1 0
start-room1
room1-end
==========================
L1-room1 L2-room1 L3-room1
L1-end L2-end L3-end
```

---

## Requirements
- Go 1.21 or later
- ANSI-compatible terminal (for colored debug output)

---

## Notes
- Ensures input validity (unique rooms, valid coordinates, connected graph).  
- Optimizes for **parallel ant movement** to reduce total steps.  
- Clear separation of parsing, graph construction, solving, and scheduling logic.  
