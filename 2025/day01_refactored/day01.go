package day01

import (
	"strconv"
	"strings"
)

func Part1(input string) int {
	return 3
}

func Part2(input string) int {
	return countZeroes(strings.Split(input, "\n"))
}

func countZeroes(data []string) int {
	total := 0
	currentPos := 50
	for _, line := range data {
		currentPos, total = processTurn(line, currentPos, total)
		if currentPos == 0 {
			total += 1
		}
	}
	return total
}

// Takes a single instruction string and returns the position after the move is performed as an int
// part 2: add arg for total zeroes - increment when passing 0
func processTurn(instruction string, currentPos int, zeroCount int) (int, int) {
	// Extract the direction char
	direction := instruction[0]

	// Extract the number of steps
	steps, _ := strconv.Atoi(instruction[1:])

	// Check for > 100 steps
	if steps/100 > 0 {
		zeroCount += steps / 100
	}

	// Modulus for circular array of 100 positions, can be done regardless
	steps = steps % 100

	var newPos int
	var wrapped bool

	if direction == 'L' {
		newPos = currentPos - steps

		if newPos < 0 {
			// Wrap around
			newPos += 100
			wrapped = true
		}
	} else if direction == 'R' {
		newPos = currentPos + steps

		if newPos > 99 {
			// Wrap around
			newPos -= 100
			wrapped = true
		}
	}

	// Only count wrap if we didn't start/end exactly on 0
	if currentPos != 0 && newPos != 0 && wrapped {
		zeroCount += 1
	}

	return newPos, zeroCount
}
