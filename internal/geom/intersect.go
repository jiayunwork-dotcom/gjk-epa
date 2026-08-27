package geom

import "math"

func mathSqrt(x float64) float64 {
	return math.Sqrt(x)
}

func TriangleContainsOrigin(a, b, c Vector2, eps float64) bool {
	if eps <= 0 {
		eps = DefaultEpsilon
	}
	c1 := a.Cross(b)
	c2 := b.Cross(c)
	c3 := c.Cross(a)
	pos := c1 > eps || c2 > eps || c3 > eps
	neg := c1 < -eps || c2 < -eps || c3 < -eps
	return !(pos && neg)
}

func PointInPolygon(p *Polygon, pt Vector2) bool {
	n := p.Len()
	inside := false
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		vi, vj := p.Vertices[i], p.Vertices[j]
		if (vi.Y > pt.Y) != (vj.Y > pt.Y) {
			xCross := (vj.X-vi.X)*(pt.Y-vi.Y)/(vj.Y-vi.Y) + vi.X
			if pt.X < xCross {
				inside = !inside
			}
		}
	}
	return inside
}

func SegmentsIntersect(a1, a2, b1, b2 Vector2) bool {
	d1 := a2.Sub(a1)
	d2 := b2.Sub(b1)
	denom := d1.Cross(d2)
	diff := b1.Sub(a1)
	eps := DefaultEpsilon
	if mathAbs(denom) <= eps {
		if mathAbs(d1.Cross(diff)) > eps {
			return false
		}
		return segmentOverlaps(a1, a2, b1, b2)
	}
	t := diff.Cross(d2) / denom
	u := diff.Cross(d1) / denom
	return t >= -eps && t <= 1+eps && u >= -eps && u <= 1+eps
}

func segmentOverlaps(a1, a2, b1, b2 Vector2) bool {
	proj := func(v Vector2) float64 { return v.X }
	if mathAbs(a1.X-a2.X) <= DefaultEpsilon && mathAbs(b1.X-b2.X) <= DefaultEpsilon {
		proj = func(v Vector2) float64 { return v.Y }
	}
	return intervalOverlap(proj(a1), proj(a2), proj(b1), proj(b2))
}

func intervalOverlap(a, b, c, d float64) bool {
	return mathMax(a, b) >= mathMin(c, d) && mathMax(c, d) >= mathMin(a, b)
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func mathMin(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
