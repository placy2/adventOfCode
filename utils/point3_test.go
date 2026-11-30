package utils

import "testing"

func TestPoint3Value(t *testing.T) {
	point := Point3{X: 1, Y: 2, Z: 3}

	if point.X != 1 || point.Y != 2 || point.Z != 3 {
		t.Errorf("Point3 fields = (%d, %d, %d), want (1, 2, 3)", point.X, point.Y, point.Z)
	}
}

func TestPoint3Equality(t *testing.T) {
	point := Point3{X: 1, Y: 2, Z: 3}

	if point != (Point3{X: 1, Y: 2, Z: 3}) {
		t.Error("equal points are not equal")
	}
	if point == (Point3{X: 2, Y: 2, Z: 3}) {
		t.Error("points with different X values are equal")
	}
	if point == (Point3{X: 1, Y: 3, Z: 3}) {
		t.Error("points with different Y values are equal")
	}
	if point == (Point3{X: 1, Y: 2, Z: 4}) {
		t.Error("points with different Z values are equal")
	}
}

func TestPoint3Add(t *testing.T) {
	got := (Point3{X: 1, Y: 2, Z: 3}).Add(Point3{X: 3, Y: 4, Z: 5})
	want := Point3{X: 4, Y: 6, Z: 8}

	if got != want {
		t.Errorf("Add = %v, want %v", got, want)
	}
}

func TestPoint3Subtract(t *testing.T) {
	got := (Point3{X: 4, Y: 6, Z: 8}).Subtract(Point3{X: 3, Y: 4, Z: 5})
	want := Point3{X: 1, Y: 2, Z: 3}

	if got != want {
		t.Errorf("Subtract = %v, want %v", got, want)
	}
}

func TestPoint3ManhattanDistance(t *testing.T) {
	got := (Point3{X: 1, Y: 2, Z: 3}).ManhattanDistanceTo(Point3{X: 4, Y: 6, Z: 8})

	if got != 12 {
		t.Errorf("ManhattanDistance = %f, want 12", got)
	}
}
