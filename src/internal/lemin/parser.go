package lemin

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//--------------------------------------------------------------------------------------|

func parseInput(input string) (colony, error) {
	cln := colony{}

	rawCln, err := getRawColony(input)
	if err != nil {
		return cln, errors.New("ERROR: invalid data format")
	}

	if err = notValid(rawCln); err != nil {
		return cln, err
	}

	cln, err = getColony(rawCln)
	if err != nil {
		return cln, err
	}
	printColony(cln)

	return cln, nil
}

//--------------------------------------------------------------------------------------|

func getRawColony(input string) (rawColony, error) {
	rawCln := rawColony{}

	ruleRegex := strings.Join([]string{
		`^[ \t]*(\d+)[ \t]*$`, // number of ants
		`^[ \t]*([a-zA-Z0-9_]+)[ \t]+(-?\d{1,9})[ \t]+(-?\d{1,9})[ \t]*$`, // room
		`^[ \t]*(##[ \t]*start)[ \t]*$`,                                   // start
		`^[ \t]*(##[ \t]*end)[ \t]*$`,                                     // end
		`^[ \t]*([a-zA-Z0-9_]+[ \t]*-[ \t]*[a-zA-Z0-9_]+)[ \t]*$`,         // link
	}, "|")

	re := regexp.MustCompile(ruleRegex)

	lines := strings.Split(input, "\n")
	expectStart := false
	expectEnd := false

	for _, line := range lines {
		if strings.TrimSpace(line) == "" ||
			(strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) {
			continue
		}

		finding := re.FindAllStringSubmatch(line, -1)
		if len(finding) == 0 {
			continue
		}

		match := finding[0]

		switch {
		case match[1] != "":
			n, err := strconv.Atoi(match[1])
			if err != nil {
				return rawCln, fmt.Errorf("invalid number of ants: %v", err)
			}
			rawCln.numLems = n

		case match[2] != "" && match[3] != "" && match[4] != "":
			room := fmt.Sprintf("%s %s %s", match[2], match[3], match[4])
			rawCln.rooms = append(rawCln.rooms, room)

			if expectStart {
				if rawCln.start != nil {
					return rawCln, errors.New("ERROR: invalid data format")
				}
				rawCln.start = new(string)
				*rawCln.start = match[2]
				expectStart = false
			}
			if expectEnd {
				if rawCln.end != nil {
					return rawCln, errors.New("ERROR: invalid data format")
				}
				rawCln.end = new(string)
				*rawCln.end = match[2]
				expectEnd = false
			}

		case match[5] != "":
			expectStart = true

		case match[6] != "":
			expectEnd = true

		case match[7] != "":
			rawCln.links = append(rawCln.links, match[7])
		}
	}

	if expectStart {
		return rawCln, errors.New("ERROR: invalid data format")
	}
	if expectEnd {
		return rawCln, errors.New("ERROR: invalid data format")
	}

	return rawCln, nil
}

//--------------------------------------------------------------------------------------|

func getColony(rawCln rawColony) (colony, error) {
	cln := colony{
		numLems: rawCln.numLems,
		rooms:   make(map[string]*node),
	}

	for _, r := range rawCln.rooms {
		parts := strings.Fields(r)
		if len(parts) != 3 {
			return cln, fmt.Errorf("invalid room format: %s", r)
		}
		name := parts[0]
		if strings.HasPrefix(name, "L") {
			return cln, fmt.Errorf("invalid room name (cannot start with 'L'): %s", name)
		}

		if _, exists := cln.rooms[name]; exists {
			return cln, fmt.Errorf("duplicate room name found: %s", name)
		}

		x, err1 := strconv.Atoi(parts[1])
		y, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil {
			return cln, fmt.Errorf("invalid coordinates for room: %s", r)
		}
		cln.rooms[name] = &node{name: name, x: x, y: y}
	}

	for _, l := range rawCln.links {
		parts := strings.Split(l, "-")
		if len(parts) != 2 {
			return cln, fmt.Errorf("invalid link format: %s", l)
		}
		a, b := cln.rooms[parts[0]], cln.rooms[parts[1]]
		if a == nil || b == nil {
			return cln, fmt.Errorf("link refers to unknown room: %s", l)
		}
		if a != cln.end {
			a.neighbors = append(a.neighbors, b)
		}

	}

	if rawCln.start != nil {
		cln.start = cln.rooms[*rawCln.start]
	}
	if rawCln.end != nil {
		cln.end = cln.rooms[*rawCln.end]
	}

	return cln, nil
}

//--------------------------------------------------------------------------------------|

func notValid(rawCln rawColony) error {
	if rawCln.numLems < 1 {
		return errors.New("ERROR: invalid data format, invalid number of Ants")
	}
	if len(rawCln.rooms) < 1 {
		return errors.New("ERROR: invalid data format, invalid number of Rooms")
	}
	if len(rawCln.links) < 1 {
		return errors.New("ERROR: invalid data format, invalid number of Links")
	}
	if rawCln.start == nil {
		return errors.New("ERROR: invalid data format, no start room found")
	}
	if rawCln.end == nil {
		return errors.New("ERROR: invalid data format, no end room found")
	}

	return nil
}

//--------------------------------------------------------------------------------------|

func printColony(cln colony) {
	yellow, green, unset := "\033[1;38;2;255;255;m",
		"\033[1;38;2;;255;m", "\033[m"

	fmt.Printf("numLems %s%d%s\n\n", green, cln.numLems, unset)
	for name, room := range cln.rooms {
		name = yellow + name + unset
		xStr := fmt.Sprintf("%s%d%s", green, room.x, unset)
		yStr := fmt.Sprintf("%s%d%s", green, room.y, unset)
		fmt.Printf("%s {%s;%s}:\n", name, xStr, yStr)
		for _, neighbore := range room.neighbors {
			name = yellow + neighbore.name + unset
			xStr = fmt.Sprintf("%s%d%s", green, neighbore.x, unset)
			yStr = fmt.Sprintf("%s%d%s", green, neighbore.y, unset)
			fmt.Printf("  |--> %s {%s;%s}\n", name, xStr, yStr)
		}
	}
	fmt.Printf("\nstart %s%s%s\n", yellow, cln.start.name, unset)
	fmt.Printf("end %s%s%s\n", yellow, cln.end.name, unset)

	fmt.Println(unset)
}
