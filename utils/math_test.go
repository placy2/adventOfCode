package utils

import (
	"testing"
)

func TestAbs(t *testing.T) {
	testCases := []struct {
		name     string
		input    int
		expected int
	}{
		{name: "Positive number", input: 5, expected: 5},
		{name: "Negative number", input: -5, expected: 5},
		{name: "Zero", input: 0, expected: 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Abs(tc.input)
			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}

func TestMod(t *testing.T) {
	testCases := []struct {
		name     string
		a        int
		n        int
		expected int
	}{
		{name: "Positive a, positive n", a: 5, n: 3, expected: 2},
		{name: "Negative a, positive n", a: -1, n: 100, expected: 99},
		{name: "Positive a, negative n", a: 1, n: -100, expected: -99},
		{name: "Negative a, negative n", a: -1, n: -100, expected: -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Mod(tc.a, tc.n)
			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}

func TestGCD(t *testing.T) {
	testCases := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{name: "GCD of 48 and 18", a: 48, b: 18, expected: 6},
		{name: "GCD of 56 and 98", a: 56, b: 98, expected: 14},
		{name: "GCD of 101 and 10", a: 101, b: 10, expected: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GCD(tc.a, tc.b)
			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}

func TestLCM(t *testing.T) {
	testCases := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{name: "LCM of 4 and 5", a: 4, b: 5, expected: 20},
		{name: "LCM of 6 and 8", a: 6, b: 8, expected: 24},
		{name: "LCM of 7 and 3", a: 7, b: 3, expected: 21},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := LCM(tc.a, tc.b)
			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}
