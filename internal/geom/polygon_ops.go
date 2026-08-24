package geom

// NormalizeWinding 把多边形顶点整理为逆时针环绕。
// 若当前为顺时针则整体翻转顶点顺序。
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

// EnsureCCW 原地把多边形整理为逆时针环绕（修改顶点顺序）。
func EnsureCCW(p *Polygon) {
	if SignedArea(p) < 0 {
		for i, j := 0, len(p.Vertices)-1; i < j; i, j = i+1, j-1 {
			p.Vertices[i], p.Vertices[j] = p.Vertices[j], p.Vertices[i]
		}
	}
}

// RemoveDuplicates 去除相邻重复顶点（含首尾重复）。
// 返回剩余顶点数。
func RemoveDuplicates(p *Polygon) int {
	eps := DefaultEpsilon
	vs := p.Vertices[:0]
	for _, v := range p.Vertices {
		if len(vs) == 0 || !v.Equal(vs[len(vs)-1], eps) {
			vs = append(vs, v)
		}
	}
	// 首尾重复。
	if len(vs) > 1 && vs[0].Equal(vs[len(vs)-1], eps) {
		vs = vs[:len(vs)-1]
	}
	p.Vertices = vs
	return len(vs)
}

// TranslateBy 返回整体平移后的新多边形。
func TranslateBy(p *Polygon, offset Vector2) *Polygon {
	return Translate(offset).ApplyPolygon(p)
}

// RotateBy 返回绕多边形质心旋转 θ 后的新多边形。
func RotateBy(p *Polygon, theta float64) *Polygon {
	center := p.Centroid()
	return RotateAbout(center, theta).ApplyPolygon(p)
}

// ScaleAbout 返回按质心缩放因子 s 后的新多边形（测试/构造辅助）。
func ScaleAbout(p *Polygon, s float64) *Polygon {
	center := p.Centroid()
	out := make([]Vector2, p.Len())
	for i, v := range p.Vertices {
		out[i] = center.Add(v.Sub(center).Scale(s))
	}
	return &Polygon{Vertices: out}
}

// BoundingOverlap 判断两多边形包围盒是否重叠（快速预筛）。
func BoundingOverlap(a, b *Polygon) bool {
	amin, amax := a.AABB()
	bmin, bmax := b.AABB()
	return intervalOverlap(amin.X, amax.X, bmin.X, bmax.X) &&
		intervalOverlap(amin.Y, amax.Y, bmin.Y, bmax.Y)
}

// Diameter 返回多边形直径的近似上界（包围盒对角线）。
func Diameter(p *Polygon) float64 {
	min, max := p.AABB()
	return min.Distance(max)
}
