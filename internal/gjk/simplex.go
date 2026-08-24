package gjk

import "gjk-epa/internal/geom"

// SimplexPoint 是闵可夫斯基差 A⊖B 上的一个支撑顶点，同时保留
// 它在 A、B 上的来源顶点，用于求解最近点对时反解出两体上的点。
//
// 它是 geom.MinkowskiVertex 的别名：W = A - B 为 A⊖B 上的支撑点，
// A、B 为产生该支撑点的来源顶点。
type SimplexPoint = geom.MinkowskiVertex

var origin = geom.Vector2{}

// Simplex 保存 GJK 迭代中的单纯形顶点（1~3 个）。
type Simplex struct {
	Points []SimplexPoint
}

// NewSimplex 从单个支撑点构造初始单纯形。
func NewSimplex(p SimplexPoint) *Simplex {
	return &Simplex{Points: []SimplexPoint{p}}
}

// Len 返回单纯形顶点数。
func (s *Simplex) Len() int {
	return len(s.Points)
}

// Vertex 返回第 i 个顶点。
func (s *Simplex) Vertex(i int) SimplexPoint {
	return s.Points[i]
}

// Add 追加一个顶点；若顶点已存在（容差内）则忽略并返回 false。
func (s *Simplex) Add(p SimplexPoint, eps float64) bool {
	for _, q := range s.Points {
		if q.W.Equal(p.W, eps) {
			return false
		}
	}
	s.Points = append(s.Points, p)
	return true
}

// Replace 用给定的顶点子集替换单纯形内容（GJK 降维）。
func (s *Simplex) Replace(subset []SimplexPoint) {
	s.Points = append(s.Points[:0], subset...)
}

// ClosestToOrigin 求单纯形上距离原点最近的点，并返回：
//   - closest.W = 最近点（在 A⊖B 上）；
//   - closest.A / closest.B = 按同样凸组合反解的两体最近点对；
//   - subset = 支撑该最近点的最小顶点子集（供 GJK 降维）。
func (s *Simplex) ClosestToOrigin() (closest SimplexPoint, subset []SimplexPoint) {
	switch len(s.Points) {
	case 1:
		return s.Points[0], []SimplexPoint{s.Points[0]}
	case 2:
		return closestOnSegmentToOrigin(s.Points[0], s.Points[1])
	case 3:
		return closestOnTriangleToOrigin(s.Points[0], s.Points[1], s.Points[2])
	default:
		// 4 个点只出现在 EPA 扩展前的瞬时状态，这里保守取第一个。
		return s.Points[0], []SimplexPoint{s.Points[0]}
	}
}

// closestOnSegmentToOrigin 求线段 (p0,p1) 上距原点的最近点。
func closestOnSegmentToOrigin(p0, p1 SimplexPoint) (SimplexPoint, []SimplexPoint) {
	q, t := geom.ClosestOnSegment(origin, p0.W, p1.W)
	switch {
	case t <= 0:
		return p0, []SimplexPoint{p0}
	case t >= 1:
		return p1, []SimplexPoint{p1}
	}
	return SimplexPoint{
		W: q,
		A: p0.A.Add(p1.A.Sub(p0.A).Scale(t)),
		B: p0.B.Add(p1.B.Sub(p0.B).Scale(t)),
	}, []SimplexPoint{p0, p1}
}

// closestOnTriangleToOrigin 求三角形上距原点的最近点，并给出重心凸组合。
func closestOnTriangleToOrigin(p0, p1, p2 SimplexPoint) (SimplexPoint, []SimplexPoint) {
	q, subset := geom.ClosestOnTriangle(origin, p0.W, p1.W, p2.W)

	// 由最近点反推顶点子集在 pts 中的索引。
	pts := []SimplexPoint{p0, p1, p2}
	var idx []int
	for i, p := range pts {
		for _, sv := range subset {
			if p.W.Equal(sv, geom.DefaultEpsilon) {
				idx = append(idx, i)
				break
			}
		}
	}
	if len(idx) != len(subset) {
		// 顶点匹配失败（浮点边界），退化为最近边上点。
		return closestOnSegmentToOrigin(p0, p1)
	}

	var out SubsetWeight
	switch len(idx) {
	case 1:
		return pts[idx[0]], []SimplexPoint{pts[idx[0]]}
	case 2:
		i, j := idx[0], idx[1]
		t := paramAlong(pts[i].W, pts[j].W, q)
		if t <= 0 {
			return pts[i], []SimplexPoint{pts[i]}
		}
		if t >= 1 {
			return pts[j], []SimplexPoint{pts[j]}
		}
		return SimplexPoint{
			W: q,
			A: pts[i].A.Add(pts[j].A.Sub(pts[i].A).Scale(t)),
			B: pts[i].B.Add(pts[j].B.Sub(pts[i].B).Scale(t)),
		}, []SimplexPoint{pts[i], pts[j]}
	default:
		out = barycentric(pts[idx[0]].W, pts[idx[1]].W, pts[idx[2]].W, q)
		return SimplexPoint{
			W: q,
			A: pts[idx[0]].A.Scale(out.A).Add(pts[idx[1]].A.Scale(out.B)).Add(pts[idx[2]].A.Scale(out.C)),
			B: pts[idx[0]].B.Scale(out.A).Add(pts[idx[1]].B.Scale(out.B)).Add(pts[idx[2]].B.Scale(out.C)),
		}, []SimplexPoint{pts[idx[0]], pts[idx[1]], pts[idx[2]]}
	}
}

// SubsetWeight 是三顶点凸组合的权重。
type SubsetWeight struct {
	A float64
	B float64
	C float64
}

// paramAlong 求点 q 在线段 (x,y) 上的参数 t∈[0,1]。
func paramAlong(x, y, q geom.Vector2) float64 {
	l2 := y.Sub(x).NormSq()
	if l2 <= 0 {
		return 0
	}
	t := q.Sub(x).Dot(y.Sub(x)) / l2
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

// barycentric 用叉积解 2×2 线性系统，返回 q = λA·a + λB·b + λC·c 的权重。
func barycentric(a, b, c, q geom.Vector2) SubsetWeight {
	ab := b.Sub(a)
	ac := c.Sub(a)
	d := q.Sub(a)
	denom := ab.Cross(ac)
	if denom == 0 {
		// 退化三角形：中点权重复用。
		return SubsetWeight{A: 1.0 / 3, B: 1.0 / 3, C: 1.0 / 3}
	}
	lambdaB := d.Cross(ac) / denom
	lambdaC := ab.Cross(d) / denom
	return SubsetWeight{
		A: 1 - lambdaB - lambdaC,
		B: lambdaB,
		C: lambdaC,
	}
}
