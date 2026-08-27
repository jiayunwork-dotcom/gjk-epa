package geom

func SignedArea(p *Polygon) float64 {
	n := p.Len()
	if n < 3 {
		return 0
	}
	var sum float64
	for i := 0; i < n; i++ {
		a := p.Vertices[i]
		b := p.Vertices[(i+1)%n]
		sum += a.X*b.Y - a.Y*b.X
	}
	return sum * 0.5
}

func Area(p *Polygon) float64 {
	return mathAbs(SignedArea(p))
}

func IsAreaZero(p *Polygon, eps float64) bool {
	return mathAbs(SignedArea(p)) <= eps
}

func CrossSum(p *Polygon) float64 {
	n := p.Len()
	var sum float64
	for i := 0; i < n; i++ {
		e := p.EdgeVector(i)
		sum += mathAbs(e.Cross(p.EdgeVector((i + 1) % n)))
	}
	return sum
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
