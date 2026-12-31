package nanosvg

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSortEdges(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	for n := range 60 {
		var r rasterizer
		for i := range n {
			y := float32(rnd.IntN(9)-4) / 2 // many are equal
			if rnd.IntN(8) == 0 {
				y = float32(math.Copysign(0, -1))
			}
			r.edges = append(r.edges, edge{y0: y, dir: i})
		}
		want := slices.Clone(r.edges)
		slices.SortStableFunc(want, func(a, b edge) int {
			switch {
			case a.y0 < b.y0:
				return -1
			case a.y0 > b.y0:
				return 1
			}
			return 0
		})
		r.sortEdges()
		if !slices.Equal(r.edges, want) {
			t.Fatalf("%d edges: %v, want %v", n, r.edges, want)
		}
	}
}

func TestFlattenCubicBez_withoutLength(t *testing.T) {
	var r rasterizer
	b := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			r.flattenCubicBez(3, 3, 3, 3, 3, 3, 3, 3, 0, 0)
		}
	})
	if len(r.points) != 0 || b.NsPerOp() > 1000 { // it was about 10000
		t.Errorf("%d points in %v", len(r.points), b)
	}
}
