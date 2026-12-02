package day01

import (
	"placy2_aoc/utils"
	"sort"
	"strconv"
)

func inputToSortedCounts(input string) []kv {
	// Create map of id -> count as we go through lines
	counts := make(map[string]int)
	lines := utils.Lines(input)

	for _, line := range lines {
		_, ok := counts[line]
		if ok {
			counts[line] = counts[line] + 1
		} else {
			counts[line] = 1
		}
	}

	// Turn into slice to sort by count
	var pairs []kv
	for k, v := range counts {
		pairs = append(pairs, kv{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Count > pairs[j].Count
	})

	return pairs
}

func Part1(input string) int {
	pairs := inputToSortedCounts(input)

	total := 1
	// Grab top 3 (highest)
	for i := range 3 {
		idNum, _ := strconv.Atoi(pairs[i].Id)
		total = total * idNum
	}
	return total
}

func Part2(input string) int {
	pairs := inputToSortedCounts(input)

	// Grab bottom 3 (lowest)
	total := 1
	stop := len(pairs) - 4
	for i := len(pairs) - 1; i > stop; i-- {
		idNum, _ := strconv.Atoi(pairs[i].Id)
		total = total * idNum
	}
	return total
}

type kv struct {
	Id    string
	Count int
}
