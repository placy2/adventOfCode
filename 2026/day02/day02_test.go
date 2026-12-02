package day02

import (
	"os"
	"placy2_aoc/utils"
	"testing"
)

func TestScaffold(t *testing.T) {
	testCases := []struct {
		name      string
		filePath  string
		funcToRun func(string) int
		expected  int
	}{
		{name: "Example Part 1:1", filePath: "./testdata/example1.txt", funcToRun: Part1, expected: 16},
		{name: "Example Part 1:2", filePath: "./testdata/example2.txt", funcToRun: Part1, expected: 30},
		{name: "Example Part 1:3", filePath: "./testdata/example3.txt", funcToRun: Part1, expected: 35},
		{name: "Example Part 2", filePath: "./testdata/example.txt", funcToRun: Part2, expected: 103},
		{name: "Actual Part 1", filePath: "./testdata/input.txt", funcToRun: Part1},
		{name: "Actual Part 2", filePath: "./testdata/input.txt", funcToRun: Part2},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := os.Stat(tc.filePath)
			if os.IsNotExist(err) {
				t.Skip("Skipping test because input file does not exist: " + tc.filePath)

			}
			input := utils.ReadInput(tc.filePath)
			result := tc.funcToRun(input)

			if tc.expected != 0 && result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			} else {
				t.Logf("Result for %s: %d", tc.name, result)
			}
		})
	}
}
