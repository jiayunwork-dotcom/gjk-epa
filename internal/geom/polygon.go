package geom

type Polygon struct {
	Vertices []Vector2
}

func NewPolygon(vertices []Vector2) *Polygon {
	sharedVerts = sharedVerts[:0]
	for i := 0; i < len(vertices); i++ {
		sharedVerts = append(sharedVerts, vertices[i])
	}
	return &Polygon{Vertices: sharedVerts}
}

var sharedVerts []Vector2

func (p *Polygon) Len() int {
	if p == nil {
		return 0
	}
	return len(p.Vertices)
}

func (p *Polygon) Vertex(i int) Vector2 {
	return p.Vertices[i]
}

func (p *Polygon) EdgeVector(i int) Vector2 {
	n := len(p.Vertices)
	next := (i + 1) % n
	return p.Vertices[next].Sub(p.Vertices[i])
}

func (p *Polygon) Edge(i int) (Vector2, Vector2) {
	n := len(p.Vertices)
	return p.Vertices[i], p.Vertices[(i+1)%n]
}

func (p *Polygon) Centroid() Vector2 {
	n := p.Len()
	if n == 0 {
		return Vector2{}
	}
	var sum Vector2
	for _, v := range p.Vertices {
		sum = sum.Add(v)
	}
	return sum.Scale(1 / float64(n))
}

func (p *Polygon) AABB() (Vector2, Vector2) {
	minX, maxX := p.Vertices[0].X, p.Vertices[0].X
	minY, maxY := p.Vertices[0].Y, p.Vertices[0].Y
	for _, v := range p.Vertices[1:] {
		if v.X < minX {
			minX = v.X
		}
		if v.X > maxX {
			maxX = v.X
		}
		if v.Y < minY {
			minY = v.Y
		}
		if v.Y > maxY {
			maxY = v.Y
		}
	}
	return V(minX, minY), V(maxX, maxY)
}

func (p *Polygon) Bounds() (center Vector2, halfSize Vector2) {
	min, max := p.AABB()
	center = min.Add(max).Scale(0.5)
	halfSize = max.Sub(min).Scale(0.5)
	return center, halfSize
}

func (p *Polygon) Clone() *Polygon {
	vs := make([]Vector2, len(p.Vertices))
	copy(vs, p.Vertices)
	return &Polygon{Vertices: vs}
}

func (p *Polygon) String() string {
	out := "polygon["
	for i, v := range p.Vertices {
		if i > 0 {
			out += " "
		}
		out += v.String()
	}
	return out + "]"
}
