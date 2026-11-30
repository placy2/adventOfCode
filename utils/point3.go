package utils

import "math"

type Point3 struct {
	X int
	Y int
	Z int
}

func NewPoint3(x, y, z int) Point3 {
	return Point3{X: x, Y: y, Z: z}
}

func (p Point3) Add(other Point3) Point3 {
	return Point3{X: p.X + other.X, Y: p.Y + other.Y, Z: p.Z + other.Z}
}

func (p Point3) Subtract(other Point3) Point3 {
	return Point3{X: p.X - other.X, Y: p.Y - other.Y, Z: p.Z - other.Z}
}

func (p *Point3) Move(dx, dy, dz int) {
	p.X += dx
	p.Y += dy
	p.Z += dz
}

func (p Point3) DistanceTo(other Point3) float64 {
	dx := float64(p.X - other.X)
	dy := float64(p.Y - other.Y)
	dz := float64(p.Z - other.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func (p Point3) ManhattanDistanceTo(other Point3) float64 {
	dx := float64(p.X - other.X)
	dy := float64(p.Y - other.Y)
	dz := float64(p.Z - other.Z)
	return math.Abs(dx) + math.Abs(dy) + math.Abs(dz)
}

func (p Point3) SquareDistanceTo(other Point3) float64 {
	dx := float64(p.X - other.X)
	dy := float64(p.Y - other.Y)
	dz := float64(p.Z - other.Z)
	return dx*dx + dy*dy + dz*dz
}
