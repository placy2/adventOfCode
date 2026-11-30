package utils

import (
	"testing"
)

func TestPoint(t *testing.T) {
	p1 := NewPoint(1, 2)
	p2 := NewPoint(3, 4)

	if p1.X != 1 || p1.Y != 2 {
		t.Errorf("Expected point to be (1, 2), got (%d, %d)", p1.X, p1.Y)
	}

	if p2.X != 3 || p2.Y != 4 {
		t.Errorf("Expected point to be (3, 4), got (%d, %d)", p2.X, p2.Y)
	}

	sum := p1.Add(p2)
	if sum.X != 4 || sum.Y != 6 {
		t.Errorf("Expected sum of points to be (4, 6), got (%d, %d)", sum.X, sum.Y)
	}

	difference := p1.Subtract(p2)
	if difference.X != -2 || difference.Y != -2 {
		t.Errorf("Expected difference of points to be (-2, -2), got (%d, %d)", difference.X, difference.Y)
	}

	p1.Move(5, 6)
	if p1.X != 6 || p1.Y != 8 {
		t.Errorf("Expected point to be (6, 8) after moving by (5, 6), got (%d, %d)", p1.X, p1.Y)
	}

	distance := p1.DistanceTo(p2)
	expectedDistance := 5.0 // Distance between (6, 8) and (3, 4)
	if distance != expectedDistance {
		t.Errorf("Expected distance to be %f, got %f", expectedDistance, distance)
	}

	manhattanDistance := p1.ManhattanDistanceTo(p2)
	expectedManhattanDistance := 7.0 // Manhattan distance between (6, 8) and (3, 4)
	if manhattanDistance != expectedManhattanDistance {
		t.Errorf("Expected Manhattan distance to be %f, got %f", expectedManhattanDistance, manhattanDistance)
	}

	squareDistance := p1.SquareDistanceTo(p2)
	expectedSquareDistance := 25.0 // Square distance between (6, 8) and (3, 4)
	if squareDistance != expectedSquareDistance {
		t.Errorf("Expected square distance to be %f, got %f", expectedSquareDistance, squareDistance)
	}
}
