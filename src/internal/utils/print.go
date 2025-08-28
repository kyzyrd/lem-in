package utils

import (
	"fmt"
	"lem-in/internal/colony"
)

//--------------------------------------------------------------------------------------|

func printNeighbors(room *colony.Node) {
	yellow, green, unset := "\033[1;38;2;255;255;m", "\033[1;38;2;;255;m", "\033[m"
	for _, neigh := range room.Neighbors {
		name := yellow + neigh.Name + unset
		xStr := fmt.Sprintf("%s%d%s", green, neigh.X, unset)
		yStr := fmt.Sprintf("%s%d%s", green, neigh.Y, unset)
		fmt.Printf("  |--> %s {%s;%s}\n", name, xStr, yStr)
	}
}

//--------------------------------------------------------------------------------------|

func PrintColony(cln colony.Colony) {
	yellow, green, unset := "\033[1;38;2;255;255;m", "\033[1;38;2;;255;m", "\033[m"
	fmt.Printf("numLems %s%d%s\n\n", green, cln.NumAnts, unset)
	for name, room := range cln.Rooms {
		name = yellow + name + unset
		xStr := fmt.Sprintf("%s%d%s", green, room.X, unset)
		yStr := fmt.Sprintf("%s%d%s", green, room.Y, unset)
		fmt.Printf("%s {%s;%s}:\n", name, xStr, yStr)
		printNeighbors(room)
	}
	fmt.Printf("\nstart %s%s%s\n", yellow, cln.Start.Name, unset)
	fmt.Printf("end %s%s%s\n", yellow, cln.End.Name, unset)
	fmt.Println(unset)
}
