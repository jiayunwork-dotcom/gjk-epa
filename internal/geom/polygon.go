package geom

// Polygon 表示一个由逆时针有序顶点围成的简单多边形。
// 本仓只接受凸多边形：构造后请用 Validate 校验。
type Polygon struct {
	// Vertices 按环绕顺序排列，首尾不重复。
	Vertices []Vector2
}

// NewPolygon 从顶点切片构造多边形。
func NewPolygon(vertices []Vector2) *Polygon {
	return &Polygon{Vertices: vertices}
}

// Len 返回顶点数量。
func (p *Polygon) Len() int {
	if p == nil {
		return 0
	}
	return len(p.Vertices)
}

// Vertex 返回第 i 个顶点，越界时 panic（调用方应先用 Len 检查）。
func (p *Polygon) Vertex(i int) Vector2 {
	return p.Vertices[i]
}

// EdgeVector 返回第 i 条边的方向向量 v[i+1]-v[i]（i 取模）。
func (p *Polygon) EdgeVector(i int) Vector2 {
	n := len(p.Vertices)
	next := (i + 1) % n
	return p.Vertices[next].Sub(p.Vertices[i])
}

// Edge 返回第 i 条边的两个端点 (a, b)。
func (p *Polygon) Edge(i int) (Vector2, Vector2) {
	n := len(p.Vertices)
	return p.Vertices[i], p.Vertices[(i+1)%n]
}

// Centroid 返回顶点质心（凸多边形内一点，用于 GJK 初始搜索方向）。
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

// AABB 返回轴对齐包围盒 (min, max)。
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

// Bounds 返回包围盒中心与半尺寸。
func (p *Polygon) Bounds() (center Vector2, halfSize Vector2) {
	min, max := p.AABB()
	center = min.Add(max).Scale(0.5)
	halfSize = max.Sub(min).Scale(0.5)
	return center, halfSize
}

// Clone 返回顶点数据独立的拷贝。
func (p *Polygon) Clone() *Polygon {
	vs := make([]Vector2, len(p.Vertices))
	copy(vs, p.Vertices)
	return &Polygon{Vertices: vs}
}

// String 返回多边形顶点的紧凑表示。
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
