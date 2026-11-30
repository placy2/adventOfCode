package utils

import (
	"slices"
	"testing"
)

func TestSet(t *testing.T) {
	s := NewSet(1, 2, 3)

	if !s.Has(1) {
		t.Errorf("Expected set to have 1")
	}

	if s.Has(4) {
		t.Errorf("Expected set to not have 4")
	}

	s.Add(4)
	if !s.Has(4) {
		t.Errorf("Expected set to have 4 after adding it")
	}

	s.Remove(2)
	if s.Has(2) {
		t.Errorf("Expected set to not have 2 after removing it")
	}

	if s.Len() != 3 {
		t.Errorf("Expected set length to be 3, got %d", s.Len())
	}

	sortedItems := slices.Sorted(s.Items())
	expectedItems := []int{1, 3, 4}
	if !slices.Equal(sortedItems, expectedItems) {
		t.Errorf("Expected items to be %v, got %v", expectedItems, sortedItems)
	}

	type testStruct struct {
		name string
		data int
	}

	structSet := NewSet((testStruct{name: "a", data: 8}), (testStruct{name: "b", data: 90}))

	if structSet.Len() != 2 {
		t.Errorf("Expected set length to be 2, got %d", structSet.Len())
	}

	structSet.Add(testStruct{name: "a", data: 8}) // Adding duplicate

	if structSet.Len() != 2 {
		t.Errorf("Expected set length to still be 2 after adding duplicate, got %d", structSet.Len())
	}
}
