package day02

import (
	"placy2_aoc/utils"
	"slices"
)

const root string = "roygbv"

// waypoints are root, repeating infinitely
// input is 'program'
func Part1(input string) int {
	prg := []rune(input)
	runeRoot := []rune(root)
	curr := 0
	for _, r := range prg {
		subInd := slices.Index(runeRoot, r)
		// non-negative % to get relative index of next letter in runeRoot
		distToInd := utils.Mod(subInd-curr, 6)
		if distToInd == 0 {
			distToInd = 6
		}
		curr += distToInd
	}
	return curr
}

func Part2(input string) int {
	prg := []rune(input)
	// create map of counts
	counts := make(map[rune]int)
	for _, r := range prg {
		counts[r]++
	}

	runeRoot := []rune(root)
	curr := 0
	//Construct reordered prg
	for range len(prg) {
		// Maximize distance - i.e. ideally go to repeating letter, otherwise go to next furthest
		// Reverse calc on line 19, always starting at 'find the same letter' then working left
		for k := range 6 {
			subInd := utils.Mod(curr-k, 6)
			target := runeRoot[subInd]

			targetCount := counts[target]
			if targetCount != 0 {
				// "use up" one count, increment curr by
				counts[target]--
				curr = curr + (6 - k)
				break
			}
		}
	}
	return curr
}
