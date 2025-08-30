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
			if err := parseAntLine(line, &raw); err != nil {
				return raw, err
			}

		case reRoomLine.MatchString(line):
			if err := parseRoomLine(line, &raw, &expectStart, &expectEnd); err != nil {
				return raw, err
			}

		case strings.HasPrefix(line, "##"):
			if err := parseDirective(line, &raw, &expectStart, &expectEnd); err != nil {
				return raw, err
			}

		case reLinkLine.MatchString(line):
			if expectStart {
				return raw, errors.New("ERROR: ##start must be followed by a room, not a link")
			}
			if expectEnd {
				return raw, errors.New("ERROR: ##end must be followed by a room, not a link")
			}
			raw.Links = append(raw.Links, line)

		default:
			return raw, fmt.Errorf("ERROR: unknown line format: %s", line)
		}
	}

	if expectStart {
		return raw, errors.New("ERROR: ##start must be followed by a room")
	}
	if expectEnd {
		return raw, errors.New("ERROR: ##end must be followed by a room")
	}

	if raw.NumAnts < 1 || len(raw.Rooms) == 0 || len(raw.Links) == 0 || raw.Start == nil || raw.End == nil {
		return raw, errors.New("ERROR: incomplete colony data")
	}
	return raw, nil
}

//--------------------------------------------------------------------------------------|

func parseAntLine(line string, raw *RawColony) error {
	n, err := strconv.Atoi(line)
	if err != nil || n < 1 {
		return errors.New("ERROR: invalid number of ants")
	}
	raw.NumAnts = n
	return nil
}

//--------------------------------------------------------------------------------------|

func parseRoomLine(line string, raw *RawColony, expectStart, expectEnd *bool) error {
	parts := strings.Fields(line)
	raw.Rooms = append(raw.Rooms, line)

	if *expectStart {
		if raw.Start != nil {
			return errors.New("ERROR: invalid data format (multiple starts)")
		}
		raw.Start = &parts[0]
		*expectStart = false
	}
	if *expectEnd {
		if raw.End != nil {
			return errors.New("ERROR: invalid data format (multiple ends)")
		}
		raw.End = &parts[0]
		*expectEnd = false
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func parseDirective(line string, raw *RawColony, expectStart, expectEnd *bool) error {
	switch line {
	case "##start":
		if raw.Start != nil {
			return errors.New("ERROR: invalid data format (duplicate ##start)")
		}
		if *expectStart {
			return errors.New("ERROR: ##start must be followed by a room")
		}
		*expectStart = true
	case "##end":
		if raw.End != nil {
			return errors.New("ERROR: invalid data format (duplicate ##end)")
		}
		if *expectEnd {
			return errors.New("ERROR: ##end must be followed by a room")
		}
		*expectEnd = true
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func buildColony(raw RawColony) (Colony, error) {
	cln := Colony{NumAnts: raw.NumAnts, Rooms: make(map[string]*Node)}
	coords := make(map[string]bool)

	for _, line := range raw.Rooms {
		parts := strings.Fields(line)
		name := parts[0]
		x, _ := strconv.Atoi(parts[1])
		y, _ := strconv.Atoi(parts[2])

		if err := validateRoom(name, x, y, cln.Rooms, coords); err != nil {
			return cln, err
		}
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

	if *raw.Start == *raw.End {
		return cln, fmt.Errorf("ERROR: start and end cannot be the same room: %s", *raw.Start)
	}
	if cln.Start.X == cln.End.X && cln.Start.Y == cln.End.Y {
		return cln, fmt.Errorf("ERROR: start and end cannot have the same coordinates: (%d, %d)", cln.Start.X, cln.Start.Y)
	}

	return cln, nil
}

//--------------------------------------------------------------------------------------|

func validateRoom(name string, x, y int, rooms map[string]*Node, coords map[string]bool) error {
	if strings.HasPrefix(strings.ToLower(name), "l") {
		return fmt.Errorf("ERROR: invalid room name (cannot start with 'L' or 'l'): %s", name)
	}
	if rooms[name] != nil {
		return fmt.Errorf("ERROR: duplicate room: %s", name)
	}
	coordKey := fmt.Sprintf("%d,%d", x, y)
	if coords[coordKey] {
		return fmt.Errorf("ERROR: duplicate coordinates: (%d, %d)", x, y)
	}
	coords[coordKey] = true
	return nil
}
