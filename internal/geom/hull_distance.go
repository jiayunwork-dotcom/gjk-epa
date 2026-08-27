package geom

import "math"

func OriginToHullDistance(hull []Vector2) (float64, Vector2, bool) {
	if len(hull) == 0 {
		return 0, Vector2{}, false
	}
	if len(hull) == 1 {
		return hull[0].Norm(), hull[0], true
	}
	best := math.Inf(1)
	bestQ := Vector2{}
	found := false
	n := len(hull)
	for i := 0; i < n; i++ {
		a := hull[i]
		b := hull[(i+1)%n]
		q, _ := ClosestOnSegment(Vector2{}, a, b)
		d := q.Norm()
		if d < best {
			best = d
			bestQ = q
			found = true
		}
	}
	return best, bestQ, found
}

func MinkowskiOriginDistance(a, b *Polygon) (float64, Vector2, error) {
	if err := ValidatePolygon(a, DefaultEpsilon); err != nil {
		return 0, Vector2{}, err
	}
	if err := ValidatePolygon(b, DefaultEpsilon); err != nil {
		return 0, Vector2{}, err
	}
	hull := ConvexHull(MinkowskiDifference(a, b))
	if originInsideConvex(hull) {
		return 0, Vector2{}, nil
	}
	d, q, ok := OriginToHullDistance(hull)
	if !ok {
		return 0, Vector2{}, nil
	}
	return d, q, nil
}

func originInsideConvex(hull []Vector2) bool {
	if len(hull) < 3 {
		return false
	}
	sign := 0
	n := len(hull)
	for i := 0; i < n; i++ {
		a := hull[i]
		b := hull[(i+1)%n]
		c := b.Sub(a).Cross(a.Neg())
		if c > DefaultEpsilon {
			if sign < 0 {
				return false
			}
			sign = 1
		} else if c < -DefaultEpsilon {
			if sign > 0 {
				return false
			}
			sign = -1
		}
	}
	return true
}

func ContainsOrigin(a, b *Polygon) (bool, error) {
	d, _, err := MinkowskiOriginDistance(a, b)
	if err != nil {
		return false, err
	}
	return d <= DefaultEpsilon, nil
}
