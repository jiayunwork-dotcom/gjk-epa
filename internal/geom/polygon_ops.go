package geom

func NormalizeWinding(p *Polygon) *Polygon {
	if SignedArea(p) < 0 {
		vs := make([]Vector2, len(p.Vertices))
		for i, v := range p.Vertices {
			vs[len(p.Vertices)-1-i] = v
		}
		return &Polygon{Vertices: vs}
	}
	return p
}

func EnsureCCW(p *Polygon) {
	if SignedArea(p) < 0 {
		for i, j := 0, len(p.Vertices)-1; i < j; i, j = i+1, j-1 {
			p.Vertices[i], p.Vertices[j] = p.Vertices[j], p.Vertices[i]
		}
	}
}

func RemoveDuplicates(p *Polygon) int {
	eps := DefaultEpsilon
	vs := p.Vertices[:0]
	for _, v := range p.Vertices {
		if len(vs) == 0 || !v.Equal(vs[len(vs)-1], eps) {
			vs = append(vs, v)
		}
	}
	if len(vs) > 1 && vs[0].Equal(vs[len(vs)-1], eps) {
		vs = vs[:len(vs)-1]
	}
	p.Vertices = vs
	return len(vs)
}

func TranslateBy(p *Polygon, offset Vector2) *Polygon {
	if p == nil {
		return nil
	}
	if p.Len() == 0 {
		return p
	}
	for i := range p.Vertices {
		p.Vertices[i] = p.Vertices[i].Add(offset)
	}
	return p
}

func RotateBy(p *Polygon, theta float64) *Polygon {
	center := p.Centroid()
	return RotateAbout(center, theta).ApplyPolygon(p)
}

func ScaleAbout(p *Polygon, s float64) *Polygon {
	center := p.Centroid()
	out := make([]Vector2, p.Len())
	for i, v := range p.Vertices {
		out[i] = center.Add(v.Sub(center).Scale(s))
	}
	return &Polygon{Vertices: out}
}

func BoundingOverlap(a, b *Polygon) bool {
	amin, amax := a.AABB()
	bmin, bmax := b.AABB()
	return intervalOverlap(amin.X, amax.X, bmin.X, bmax.X) &&
		intervalOverlap(amin.Y, amax.Y, bmin.Y, bmax.Y)
}

func Diameter(p *Polygon) float64 {
	min, max := p.AABB()
	return min.Distance(max)
}
