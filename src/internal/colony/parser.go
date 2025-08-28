package colony

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

var (
	reAntLine  = regexp.MustCompile(`^\d+$`)
	reRoomLine = regexp.MustCompile(`^[a-zA-Z0-9_]+\s+-?\d+\s+-?\d+$`)
	reLinkLine = regexp.MustCompile(`^[a-zA-Z0-9_]+\s*-\s*[a-zA-Z0-9_]+$`)
)

//--------------------------------------------------------------------------------------|

func ParseInput(input string) (Colony, error) {
	raw, err := getRawColony(input)
	if err != nil {
		return Colony{}, err
	}
	return buildColony(raw)
}

//--------------------------------------------------------------------------------------|

func getRawColony(input string) (RawColony, error) {
	raw := RawColony{}
	lines := strings.Split(input, "\n")
	expectStart, expectEnd := false, false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) {
			continue
		}
		switch {
		case reAntLine.MatchString(line):
			n, err := strconv.Atoi(line)
			if err != nil || n < 1 {
				return raw, errors.New("ERROR: invalid number of ants")
			}
			raw.NumAnts = n
		case reRoomLine.MatchString(line):
			parts := strings.Fields(line)
			raw.Rooms = append(raw.Rooms, line)
			if expectStart {
				raw.Start = &parts[0]
				expectStart = false
			}
			if expectEnd {
				raw.End = &parts[0]
				expectEnd = false
			}
		case strings.HasPrefix(line, "##"):
			switch line {
			case "##start":
				expectStart = true
			case "##end":
				expectEnd = true
			}
		case reLinkLine.MatchString(line):
			raw.Links = append(raw.Links, line)
		default:
			return raw, fmt.Errorf("ERROR: unknown line format: %s", line)
		}
	}

	if raw.NumAnts < 1 || len(raw.Rooms) == 0 || len(raw.Links) == 0 || raw.Start == nil || raw.End == nil {
		return raw, errors.New("ERROR: incomplete colony data")
	}
	return raw, nil
}

//--------------------------------------------------------------------------------------|

func buildColony(raw RawColony) (Colony, error) {
	cln := Colony{NumAnts: raw.NumAnts, Rooms: make(map[string]*Node)}

	for _, line := range raw.Rooms {
		parts := strings.Fields(line)
		name := parts[0]
		if strings.HasPrefix(name, "L") || cln.Rooms[name] != nil {
			return cln, fmt.Errorf("ERROR: invalid or duplicate room: %s", name)
		}
		x, _ := strconv.Atoi(parts[1])
		y, _ := strconv.Atoi(parts[2])
		cln.Rooms[name] = &Node{Name: name, X: x, Y: y}
	}

	for _, link := range raw.Links {
		parts := strings.Split(link, "-")
		a, b := cln.Rooms[parts[0]], cln.Rooms[parts[1]]
		if a == nil || b == nil {
			return cln, fmt.Errorf("ERROR: link refers to unknown room: %s", link)
		}
		a.Neighbors = append(a.Neighbors, b)
		b.Neighbors = append(b.Neighbors, a)
	}

	cln.Start = cln.Rooms[*raw.Start]
	cln.End = cln.Rooms[*raw.End]

	return cln, nil
}
