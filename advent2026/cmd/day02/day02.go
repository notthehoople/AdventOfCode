package main

import (
	"AdventOfCode-go/advent2026/utils"
	"fmt"
)

type Crate struct {
	crateID int
	counter int
}

func day02(filename string, part byte, debug bool) int {
	var result int

	puzzleInput, _ := utils.ReadFile(filename)

	// The waypoints are in a repeating pattern of red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
	// so roygbv repeating forever. Let's just keep the 6 characters in a list and wrap through it.

	waypoints := make(map[int]byte, 0)
	waypoints[1] = 'r'
	waypoints[2] = 'o'
	waypoints[3] = 'y'
	waypoints[4] = 'g'
	waypoints[5] = 'b'
	waypoints[6] = 'v'

	for _, puzzleLine := range puzzleInput {

		var distance, currpos int = 0, 1
		// Loop through the program and calculate the distance travelled
		// Take each letter from the program
		// Look through the waypoints to find the matching one
		// Distance is between our current position and the matching waypoint

		for _, command := range puzzleLine {

			for waypoint_pos, waypoint := range waypoints {
				if debug {
					fmt.Printf("%s, %c, %d, %d, %c\n", puzzleLine, waypoint, waypoint_pos, currpos, command)
				}

				if waypoint == byte(command) {
					if debug {
						fmt.Println("Matched")
					}

					if waypoint_pos > currpos {
						if debug {
							fmt.Printf("%s, waypoint_pos > currpos, %d > %d, %c, %c, CurrDistance %d Adding %d\n", puzzleLine, waypoint_pos, currpos, command, waypoint, distance, (waypoint_pos - currpos))
						}
						distance += (waypoint_pos - currpos)
						currpos = waypoint_pos
					} else if waypoint_pos == currpos {
						if debug {
							fmt.Printf("%s, waypoint_pos == currpos, %d > %d, %c, %c\n", puzzleLine, waypoint_pos, currpos, command, waypoint)
						}

						distance += len(waypoints)
						currpos = waypoint_pos
					} else {
						if debug {
							fmt.Printf("%s, waypoint_pos < currpos, %d > %d, %c, %c\n", puzzleLine, waypoint_pos, currpos, command, waypoint)
						}

						distance += (len(waypoints) - currpos) + waypoint_pos
						currpos = waypoint_pos
					}
				}
			}
		}
		if debug {
			fmt.Println(distance)
		}
		result = distance
	}

	if part == 'a' {
		// Now need to iterate over the map to find the top 3 most popular crate numbers

		return result

	} else { // Part B
		// Now need to iterate over the map to find the least 3 most popular crate numbers
		result = 0
	}

	return result
}

// Main routine
func main() {
	filenamePtr, execPart, debug := utils.CatchUserInput()

	if execPart == 'z' {
		fmt.Println("Bad part choice. Available choices are 'a' and 'b'")
	} else {
		fmt.Printf("Result is: %d\n", day02(filenamePtr, execPart, debug))
	}
}
