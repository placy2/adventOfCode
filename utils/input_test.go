package utils

import (
	"testing"
)

func TestReadInput(t *testing.T) {
	testCases := []struct {
		name     string
		filePath string
		expected string
	}{
		{name: "Valid file", filePath: "./testdata/valid.txt", expected: "Hello, World!\n"},
		{name: "Non-existent file", filePath: "./testdata/nonexistent.txt", expected: "open ./testdata/nonexistent.txt: no such file or directory"},
		{name: "Sample input file", filePath: "./testdata/sample_input.txt", expected: "L68\nL30\nR48\nL5\nR60\nL55\nL1\nL99\nR14\nL82\n"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ReadInput(tc.filePath)
			if result != tc.expected {
				t.Errorf("Expected '%s', but got '%s'", tc.expected, result)
			}
		})
	}
}

func TestLines(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{name: "Multiple lines", input: "line1\nline2\nline3", expected: []string{"line1", "line2", "line3"}},
		{name: "Single line", input: "single line", expected: []string{"single line"}},
		{name: "Empty string", input: "", expected: []string{""}},
		{name: "Real input w/ trailing newline", input: ReadInput("./testdata/sample_input.txt"), expected: []string{"L68", "L30", "R48", "L5", "R60", "L55", "L1", "L99", "R14", "L82"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Lines(tc.input)
			if len(result) != len(tc.expected) {
				t.Errorf("Expected %d lines, but got %d", len(tc.expected), len(result))
				return
			}
			for i := range result {
				if result[i] != tc.expected[i] {
					t.Errorf("Expected line %d to be '%s', but got '%s'", i, tc.expected[i], result[i])
				}
			}
		})
	}
}

func TestInts(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []int
	}{
		{name: "Multiple integers", input: "1 2 3\n4 5 6", expected: []int{1, 2, 3, 4, 5, 6}},
		{name: "Negative integers", input: "-1 -2 -3\n-4 -5 -6", expected: []int{-1, -2, -3, -4, -5, -6}},
		{name: "Mixed content", input: "abc 123 def\n456 ghi", expected: []int{123, 456}},
		{name: "Prose", input: "Sensor at x=-3, y=15: 42", expected: []int{-3, 15, 42}},
		{name: "Known edgecase with hyphens", input: "Went from 3-6 to 7-9", expected: []int{3, -6, 7, -9}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Ints(tc.input)
			if len(result) != len(tc.expected) {
				t.Errorf("Expected %d integers, but got %d", len(tc.expected), len(result))
				return
			}
			for i := range result {
				if result[i] != tc.expected[i] {
					t.Errorf("Expected integer %d to be '%d', but got '%d'", i, tc.expected[i], result[i])
				}
			}
		})
	}
}
