package geom

// MinkowskiDifference 枚举 A ⊖ B = {a - b : a∈A, b∈B} 的全部顶点差。
// 结果量级为 O(n·m)，仅用于分析/测试与交叉验证，GJK 本身不枚举。
func MinkowskiDifference(a, b *Polygon) []Vector2 {
	diff := make([]Vector2, 0, a.Len()*b.Len())
	for _, va := range a.Vertices {
		for _, vb := range b.Vertices {
			diff = append(diff, va.Sub(vb))
		}
	}
	return diff
}

// MinkowskiHull 求 A ⊖ B 的凸包多边形。
func MinkowskiHull(a, b *Polygon) *Polygon {
	return HullPolygon(MinkowskiDifference(a, b))
}

// MinkowskiVertex 记录闵可夫斯基差上的一个支撑顶点及其来源：
// w = a - b，a 来自 A，b 来自 B。
type MinkowskiVertex struct {
	W Vector2
	A Vector2
	B Vector2
}

// SupportPoint 求多边形在给定方向上的支撑点（顶点点积最大）。
// 方向为零向量时返回第一个顶点。
//
// 这是 GJK 迭代的原子操作，复杂度 O(n)。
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

// SupportPair 求 A ⊖ B 在方向 dir 上的支撑顶点，同时返回 A、B 上的对应点。
func SupportPair(a, b *Polygon, dir Vector2) MinkowskiVertex {
	va := SupportPoint(a, dir)
	vb := SupportPoint(b, dir.Neg())
	v := MinkowskiVertex{
		W: va.Sub(vb),
		A: va,
		B: vb,
	}
	bindSuppLive("w", v.W)
	return v
}
