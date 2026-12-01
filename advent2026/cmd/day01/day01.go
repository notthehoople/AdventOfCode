package main

import (
	"AdventOfCode-go/advent2026/utils"
	"fmt"
)

type Crate struct {
	crateID int
	counter int
}

func top3Crates(m map[int]int) []Crate {
	var top3 [3]Crate

	n := 0

	for key, value := range m {
		// Once the list is full of items, if the next item is less popular than the lowest of the top 3, just loop
		if n == 3 && value <= top3[2].counter {
			continue
		}

		// We need to choose a slot in the list to use. If the list is full, replace the smallest
		i := n
		if n < 3 {
			n++
		} else {
			i = 2
		}

		for i > 0 && top3[i-1].counter < value {
			top3[i] = top3[i-1]
			i--
		}
		top3[i] = Crate{crateID: key, counter: value}
	}

	return top3[:n]
}

func least3Crates(m map[int]int) []Crate {
	var lowest3 [3]Crate

	lowest3[0].counter = 9999999
	lowest3[1].counter = 9999999
	lowest3[2].counter = 9999999

	n := 0

	for key, value := range m {
		// Once the list is full of items, if the next item is more popular than the lowest of the lowest 3, just loop

		if n == 3 && value >= lowest3[2].counter {
			continue
		}

		// We need to choose a slot in the list to use. If the list is full, replace the largest
		i := n
		if n < 3 {
			n++
		} else {
			i = 2
		}

		for i > 0 && lowest3[i-1].counter > value {
			lowest3[i] = lowest3[i-1]
			i--
		}
		lowest3[i] = Crate{crateID: key, counter: value}
	}

	return lowest3[:n]
}

func day01(filename string, part byte, debug bool) int {
	var result int

	puzzleInput, _ := utils.ReadFile(filename)

	findMostCommon := make(map[int]int, 0)

	var crateID int
	for _, puzzleLine := range puzzleInput {
		fmt.Sscanf(puzzleLine, "%d\n", &crateID)
		if debug {
			fmt.Printf("%d\n", crateID)
		}

		findMostCommon[crateID]++
	}

	if part == 'a' {
		// Now need to iterate over the map to find the top 3 most popular crate numbers

		crateList := top3Crates(findMostCommon)
		result = crateList[0].crateID * crateList[1].crateID * crateList[2].crateID

	} else { // Part B
		// Now need to iterate over the map to find the least 3 most popular crate numbers
		crateList := least3Crates(findMostCommon)
		result = crateList[0].crateID * crateList[1].crateID * crateList[2].crateID
	}

	return result
}

// Main routine
func main() {
	filenamePtr, execPart, debug := utils.CatchUserInput()

	if execPart == 'z' {
		fmt.Println("Bad part choice. Available choices are 'a' and 'b'")
	} else {
		fmt.Printf("Result is: %d\n", day01(filenamePtr, execPart, debug))
	}
}
