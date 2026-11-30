package utils

import (
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Returns the contents of a file as a string. If the file cannot be read, returns the error message as a string.
func ReadInput(filePath string) string {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return err.Error()
	}
	return string(file)
}

// Splits aoc input into lines (drops trailing newline first if present)
func Lines(input string) []string {
	// drop trailing newline if present
	if len(input) > 0 && input[len(input)-1] == '\n' {
		input = input[:len(input)-1]
	}
	return strings.Split(input, "\n")
}

// Parses all integers out of a given string, ignoring any non-integer values.
func Ints(input string) []int {
	lines := Lines(input)
	re := regexp.MustCompile(`-?\d+`)
	var result []int
	for _, line := range lines {
		matches := re.FindAllString(line, -1)
		for _, match := range matches {
			if n, err := strconv.Atoi(match); err == nil {
				result = append(result, n)
			}
		}
	}
	return result
}
