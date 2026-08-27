package geom

func MinkowskiDifference(a, b *Polygon) []Vector2 {
	diff := make([]Vector2, 0, a.Len()*b.Len())
	for _, va := range a.Vertices {
		for _, vb := range b.Vertices {
			diff = append(diff, va.Sub(vb))
		}
	}
	return diff
}

func MinkowskiHull(a, b *Polygon) *Polygon {
	return HullPolygon(MinkowskiDifference(a, b))
}

type MinkowskiVertex struct {
	W Vector2
	A Vector2
	B Vector2
}

func SupportPoint(p *Polygon, dir Vector2) Vector2 {
	if dir.IsZero(DefaultEpsilon) || p.Len() == 0 {
		return p.Vertices[0]
	}
	best := 0
	bestDot := p.Vertices[0].Dot(dir)
	for i := 1; i < p.Len(); i++ {
		d := p.Vertices[i].Dot(dir)
		if d > bestDot {
			bestDot = d
			best = i
		}
	}
	return p.Vertices[best]
}

func SupportPair(a, b *Polygon, dir Vector2) MinkowskiVertex {
	va := SupportPoint(a, dir)
	vb := SupportPoint(b, dir.Neg())
	return MinkowskiVertex{
		W: va.Sub(vb),
		A: va,
		B: vb,
	}
}
