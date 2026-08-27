package geom

type Convexity int

const (
	Convex Convexity = iota
	Concave
	Degenerate
)

func CheckConvex(p *Polygon, eps float64) Convexity {
	n := p.Len()
	if n < 3 {
		return Degenerate
	}
	if IsAreaZero(p, eps) {
		return Degenerate
	}

	var signs []int
	maxLenSq := 0.0
	for i := 0; i < n; i++ {
		e1 := p.EdgeVector(i)
		e2 := p.EdgeVector((i + 1) % n)
		c := e1.Cross(e2)
		l1 := e1.NormSq()
		l2 := e2.NormSq()
		if l1 > maxLenSq {
			maxLenSq = l1
		}
		if l2 > maxLenSq {
			maxLenSq = l2
		}
		switch {
		case c > eps:
			signs = append(signs, 1)
		case c < -eps:
			signs = append(signs, -1)
		default:
			signs = append(signs, 0)
		}
	}

	pos, neg := 0, 0
	for _, s := range signs {
		switch {
		case s > 0:
			pos++
		case s < 0:
			neg++
		}
	}
	if pos > 0 && neg > 0 {
		return Concave
	}
	if pos+neg == 0 {
		return Degenerate
	}
	return Convex
}

func IsConvex(p *Polygon, eps float64) bool {
	return CheckConvex(p, eps) == Convex
}
