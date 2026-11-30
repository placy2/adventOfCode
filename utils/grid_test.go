package utils

import (
	"cmp"
	"slices"
	"testing"
)

func TestGrid(t *testing.T) {
	// 4 wide x 3 tall so swapped X/Y shows up as a failure
	lines := []string{
		"#.S.",
		"..#.",
		"S..#",
	}
	identity := func(r rune) rune { return r }
	newTestGrid := func() *Grid[rune] { return NewGrid(lines, identity) }

	sortPoints := func(ps []Point) []Point {
		out := slices.Clone(ps)
		slices.SortFunc(out, func(a, b Point) int {
			return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
		})
		return out
	}
	samePoints := func(t *testing.T, got, want []Point) {
		t.Helper()
		if !slices.Equal(sortPoints(got), sortPoints(want)) {
			t.Errorf("got %v, want %v (order ignored)", sortPoints(got), sortPoints(want))
		}
	}

	t.Run("NewGrid dimensions", func(t *testing.T) {
		g := newTestGrid()
		if g.Width != 4 || g.Height != 3 {
			t.Errorf("got %dx%d, want 4x3", g.Width, g.Height)
		}
	})

	t.Run("NewGrid parse func", func(t *testing.T) {
		g := NewGrid([]string{"12", "34"}, func(r rune) int { return int(r - '0') })
		tests := []struct {
			p    Point
			want int
		}{
			{Point{0, 0}, 1},
			{Point{1, 0}, 2},
			{Point{0, 1}, 3},
			{Point{1, 1}, 4},
		}
		for _, tc := range tests {
			if got := g.Get(tc.p); got != tc.want {
				t.Errorf("Get(%v) = %d, want %d", tc.p, got, tc.want)
			}
		}
	})

	t.Run("InBounds", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			name string
			p    Point
			want bool
		}{
			{"top-left", Point{0, 0}, true},
			{"top-right", Point{3, 0}, true},
			{"bottom-left", Point{0, 2}, true},
			{"bottom-right", Point{3, 2}, true},
			{"x too large", Point{4, 0}, false},
			{"y too large", Point{0, 3}, false},
			{"x negative", Point{-1, 0}, false},
			{"y negative", Point{0, -1}, false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := g.InBounds(tc.p); got != tc.want {
					t.Errorf("InBounds(%v) = %v, want %v", tc.p, got, tc.want)
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			p    Point
			want rune
		}{
			{Point{0, 0}, '#'},
			{Point{2, 0}, 'S'},
			{Point{2, 1}, '#'},
			{Point{0, 2}, 'S'},
			{Point{3, 2}, '#'},
			{Point{1, 2}, '.'},
		}
		for _, tc := range tests {
			if got := g.Get(tc.p); got != tc.want {
				t.Errorf("Get(%v) = %q, want %q", tc.p, got, tc.want)
			}
		}
	})

	t.Run("Set", func(t *testing.T) {
		g := newTestGrid()
		p := Point{1, 1}
		g.Set(p, 'X')
		if got := g.Get(p); got != 'X' {
			t.Errorf("after Set, Get(%v) = %q, want 'X'", p, got)
		}
		if got := g.Get(Point{1, 0}); got != '.' {
			t.Errorf("Set changed a neighboring cell: Get({1 0}) = %q, want '.'", got)
		}
	})

	t.Run("Neighbors4", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			name string
			p    Point
			want []Point
		}{
			{"top-left corner", Point{0, 0}, []Point{{1, 0}, {0, 1}}},
			{"bottom-right corner", Point{3, 2}, []Point{{3, 1}, {2, 2}}},
			{"top edge", Point{1, 0}, []Point{{0, 0}, {2, 0}, {1, 1}}},
			{"interior", Point{1, 1}, []Point{{1, 0}, {1, 2}, {0, 1}, {2, 1}}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				samePoints(t, g.Neighbors4(tc.p), tc.want)
			})
		}
	})

	t.Run("Neighbors8", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			name string
			p    Point
			want []Point
		}{
			{"top-left corner", Point{0, 0}, []Point{{1, 0}, {0, 1}, {1, 1}}},
			{"top-right corner", Point{3, 0}, []Point{{2, 0}, {2, 1}, {3, 1}}},
			{"bottom-left corner", Point{0, 2}, []Point{{0, 1}, {1, 1}, {1, 2}}},
			{"bottom-right corner", Point{3, 2}, []Point{{2, 1}, {3, 1}, {2, 2}}},
			{"interior", Point{1, 1}, []Point{
				{0, 0}, {1, 0}, {2, 0},
				{0, 1}, {2, 1},
				{0, 2}, {1, 2}, {2, 2},
			}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				samePoints(t, g.Neighbors8(tc.p), tc.want)
			})
		}
	})

	t.Run("Find", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			name      string
			value     rune
			want      Point
			wantFound bool
		}{
			{"first in row-major order", 'S', Point{2, 0}, true},
			{"top-left", '#', Point{0, 0}, true},
			{"missing", 'X', Point{}, false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got, found := g.Find(tc.value)
				if found != tc.wantFound || got != tc.want {
					t.Errorf("Find(%q) = (%v, %v), want (%v, %v)", tc.value, got, found, tc.want, tc.wantFound)
				}
			})
		}
	})

	t.Run("FindAll", func(t *testing.T) {
		g := newTestGrid()
		tests := []struct {
			name  string
			value rune
			want  []Point
		}{
			{"two matches", 'S', []Point{{2, 0}, {0, 2}}},
			{"three matches", '#', []Point{{0, 0}, {2, 1}, {3, 2}}},
			{"no matches", 'X', nil},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				samePoints(t, g.FindAll(tc.value), tc.want)
			})
		}
	})

	t.Run("String", func(t *testing.T) {
		g := NewGrid([]string{"12", "34"}, func(r rune) int { return int(r - '0') })
		want := "12\n34\n"
		if got := g.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})

	t.Run("Copy is independent", func(t *testing.T) {
		g := newTestGrid()
		c := g.Copy()
		if c.Width != g.Width || c.Height != g.Height {
			t.Fatalf("copy is %dx%d, want %dx%d", c.Width, c.Height, g.Width, g.Height)
		}
		p := Point{1, 1}
		c.Set(p, 'X')
		if got := g.Get(p); got != '.' {
			t.Errorf("writing to copy changed original: Get(%v) = %q, want '.'", p, got)
		}
		if got := c.Get(p); got != 'X' {
			t.Errorf("copy Get(%v) = %q, want 'X'", p, got)
		}
	})
}
