package geom

import "sort"

func ConvexHull(pts []Vector2) []Vector2 {
	n := len(pts)
	if n <= 2 {
		out := make([]Vector2, n)
		copy(out, pts)
		return out
	}

	sorted := make([]Vector2, n)
	copy(sorted, pts)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].X != sorted[j].X {
			return sorted[i].X < sorted[j].X
		}
		return sorted[i].Y < sorted[j].Y
	})

	uniq := sorted[:0]
	for i, v := range sorted {
		if i == 0 || !v.Equal(sorted[i-1], 0) {
			uniq = append(uniq, v)
		}
	}
	if len(uniq) <= 2 {
		return uniq
	}

	cross := func(o, a, b Vector2) float64 {
		return a.Sub(o).Cross(b.Sub(o))
	}

	lower := make([]Vector2, 0, len(uniq))
	for _, p := range uniq {
		for len(lower) >= 2 && cross(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}

	upper := make([]Vector2, 0, len(uniq))
	for i := len(uniq) - 1; i >= 0; i-- {
		p := uniq[i]
		for len(upper) >= 2 && cross(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}

	lower = lower[:len(lower)-1]
	upper = upper[:len(upper)-1]
	hull := append(lower, upper...)
	return hull
}

func HullPolygon(pts []Vector2) *Polygon {
	return &Polygon{Vertices: ConvexHull(pts)}
}
