package geom

import "sort"

// ConvexHull 用 Andrew 单调链算法求点集的凸包，返回逆时针有序顶点。
//
// 本仓用于把离散点集规范化为凸多边形（例如把四角点整理成矩形），
// 以及在校验失败时的错误信息中展示期望的凸序。
// 共线点会被合并，返回的凸包至少 2 个点。
func ConvexHull(pts []Vector2) []Vector2 {
	n := len(pts)
	if n <= 2 {
		out := make([]Vector2, n)
		copy(out, pts)
		return out
	}

	sorted := make([]Vector2, n)
	copy(sorted, pts)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].X != sorted[j].X {
			return sorted[i].X < sorted[j].X
		}
		return sorted[i].Y < sorted[j].Y
	})

	// 去除重复点。
	uniq := sorted[:0]
	for i, v := range sorted {
		if i == 0 || !v.Equal(sorted[i-1], 0) {
			uniq = append(uniq, v)
		}
	}
	if len(uniq) <= 2 {
		return uniq
	}

	// 叉积判断：cross(p1,p2,p3) > 0 表示逆时针转角。
	cross := func(o, a, b Vector2) float64 {
		return a.Sub(o).Cross(b.Sub(o))
	}

	lower := make([]Vector2, 0, len(uniq))
	for _, p := range uniq {
		for len(lower) >= 2 && cross(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}

	upper := make([]Vector2, 0, len(uniq))
	for i := len(uniq) - 1; i >= 0; i-- {
		p := uniq[i]
		for len(upper) >= 2 && cross(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}

	// 去掉首尾重复点后拼接。
	lower = lower[:len(lower)-1]
	upper = upper[:len(upper)-1]
	hull := append(lower, upper...)
	return hull
}

// HullPolygon 求点集的凸包并包装成 Polygon。
func HullPolygon(pts []Vector2) *Polygon {
	return &Polygon{Vertices: ConvexHull(pts)}
}
