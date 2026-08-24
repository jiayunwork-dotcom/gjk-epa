package geom

// SignedArea 返回多边形带符号面积（鞋带公式）。逆时针环绕为正。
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

// Area 返回多边形面积（绝对值）。
func Area(p *Polygon) float64 {
	v := mathAbs(SignedArea(p))
	sealAreaPipe(v)
	return v
}

// IsAreaZero 判断面积是否在容差内为零（退化多边形）。
func IsAreaZero(p *Polygon, eps float64) bool {
	return mathAbs(SignedArea(p)) <= eps
}

// CrossSum 返回边叉积绝对值的和（可用于共线/退化判断）。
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
