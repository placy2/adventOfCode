package utils

import "fmt"

type Grid[T comparable] struct {
	Width  int
	Height int
	Cells  [][]T
}

var (
	// Directions for orthogonal neighbors (up, down, left, right)
	Up    = NewPoint(0, -1)
	Down  = NewPoint(0, 1)
	Left  = NewPoint(-1, 0)
	Right = NewPoint(1, 0)

	//Directions for diagonal neighbors
	UpLeft    = NewPoint(-1, -1)
	UpRight   = NewPoint(1, -1)
	DownLeft  = NewPoint(-1, 1)
	DownRight = NewPoint(1, 1)

	Dirs4 = []Point{Up, Down, Left, Right}
	Dirs8 = []Point{Up, Down, Left, Right, UpLeft, UpRight, DownLeft, DownRight}
)

func NewGrid[T comparable](lines []string, parseFunc func(rune) T) *Grid[T] {
	height := len(lines)
	width := len(lines[0])
	cells := make([][]T, height)
	for i := range cells {
		cells[i] = make([]T, width)
		for j, char := range lines[i] {
			cells[i][j] = parseFunc(char)
		}
	}
	return &Grid[T]{Width: width, Height: height, Cells: cells}
}

func (g *Grid[T]) InBounds(p Point) bool {
	return p.X >= 0 && p.X < g.Width && p.Y >= 0 && p.Y < g.Height
}

func (g *Grid[T]) Get(p Point) T {
	return g.Cells[p.Y][p.X]
}

func (g *Grid[T]) Set(p Point, value T) {
	g.Cells[p.Y][p.X] = value
}

// orthogonal neighbors (up, down, left, right)
func (g *Grid[T]) Neighbors4(p Point) []Point {
	validNeighbors := []Point{}

	for _, dir := range Dirs4 {
		neighbor := p.Add(dir)
		if g.InBounds(neighbor) {
			validNeighbors = append(validNeighbors, neighbor)
		}
	}

	return validNeighbors
}

// Orthogonal and diagonal neighbors (8 directions)
func (g *Grid[T]) Neighbors8(p Point) []Point {
	validNeighbors := []Point{}

	for _, dir := range Dirs8 {
		neighbor := p.Add(dir)
		if g.InBounds(neighbor) {
			validNeighbors = append(validNeighbors, neighbor)
		}
	}

	return validNeighbors
}

// Find first matching cell
func (g *Grid[T]) Find(value T) (Point, bool) {
	for r := 0; r < g.Height; r++ {
		for c := 0; c < g.Width; c++ {
			if g.Cells[r][c] == value {
				return Point{X: c, Y: r}, true
			}
		}
	}
	return Point{}, false
}

// Find all matching cells
func (g *Grid[T]) FindAll(value T) []Point {
	matchingPoints := []Point{}
	for r := 0; r < g.Height; r++ {
		for c := 0; c < g.Width; c++ {
			if g.Cells[r][c] == value {
				matchingPoints = append(matchingPoints, Point{X: c, Y: r})
			}
		}
	}
	return matchingPoints
}

// Prints grid for easier debugging
func (g *Grid[T]) String() string {
	result := ""
	for r := 0; r < g.Height; r++ {
		for c := 0; c < g.Width; c++ {
			result += fmt.Sprintf("%v", g.Cells[r][c])
		}
		result += "\n"
	}
	return result
}

// Deep copy of the grid
func (g *Grid[T]) Copy() *Grid[T] {
	newCells := make([][]T, g.Height)
	for r := range g.Cells {
		newCells[r] = make([]T, g.Width)
		copy(newCells[r], g.Cells[r])
	}
	return &Grid[T]{Width: g.Width, Height: g.Height, Cells: newCells}
}
