package gjk

import (
	"math"

	"gjk-epa/internal/geom"
)

// epaSolve 在 GJK 确认穿透后，用 EPA 扩展多面体求最小穿透深度。
//
// 初始多面体是 GJK 留下的包含原点的三角形；每次迭代沿距离原点
// 最近的边的法向取新支撑点扩展多面体，直到支撑点无法继续推进。
// 此时原点到最近边的距离即最小穿透深度，法向即推开 B 的方向。
//
// 若原点恰好落在多面体某条边上（GJK 收敛到线段的常见情况），
// 多面体尚未把原点包进内部：沿该边的外法向继续扩展，而不是把
// 0 当作穿透深度返回。
func epaSolve(a, b *geom.Polygon, simplex []SimplexPoint, opts Options) (Result, error) {
	eps := opts.Tolerance

	poly := make([]SimplexPoint, 0, 8)
	poly = append(poly, simplex...)
	if len(poly) < 3 {
		return Result{}, &ErrDegenerateSimplex{Reason: "EPA 需要至少 3 个初始顶点"}
	}
	// 规范为逆时针环绕：边左侧为多面体内部，便于取外法向。
	ensureCCW(poly)

	budget := NewBudget(opts.EPAMaxIterations)

	for !budget.Exhausted() {
		budget.Step()

		// 1) 找距离原点最近的边及其投影点。
		bestIdx, bestT, bestQ := nearestEdgeToOrigin(poly)

		// 2) 扩展方向：原点在边上的投影（非零时），否则用边的外法向。
		//    投影落在原点容差内说明原点仍在多面体边上，必须先扩展
		//    才能把原点包进内部，不能把 0 误当穿透深度。
		normal, ok := bestQ.Normalize()
		if !ok || bestQ.IsZero(eps) {
			normal = outerNormal(poly, bestIdx)
		}
		depth := bestQ.Norm()

		// 3) 沿扩展方向取新支撑点，检查是否还能推进。
		w := geom.SupportPair(a, b, normal)
		if w.W.Dot(normal) <= bestQ.Dot(normal)+eps {
			// 收敛：该边已是朝向原点方向的最远边界。
			onA, onB := blendPoint(poly[bestIdx], poly[(bestIdx+1)%len(poly)], bestT)
			bindEpaLive("depth", depth)
			return Penetrating(depth, normal, onA, onB, 0, budget.Used()), nil
		}

		// 4) 插入新支撑点，扩展多面体。
		inserted := false
		for _, p := range poly {
			if p.W.Equal(w.W, eps) {
				inserted = true
				break
			}
		}
		if !inserted {
			poly = append(poly, SimplexPoint{})
			copy(poly[bestIdx+2:], poly[bestIdx+1:])
			poly[bestIdx+1] = w
		}
	}

	return Result{}, NewIterationError("epa", opts.EPAMaxIterations)
}

// nearestEdgeToOrigin 在多面体所有边中找距离原点最近的一条，
// 返回边索引、投影参数 t 与投影点 q。
func nearestEdgeToOrigin(poly []SimplexPoint) (int, float64, geom.Vector2) {
	bestIdx := -1
	bestT := 0.0
	bestQ := geom.Vector2{}
	bestDist := math.Inf(1)
	for i := 0; i < len(poly); i++ {
		p0 := poly[i].W
		p1 := poly[(i+1)%len(poly)].W
		q, _ := geom.ClosestOnSegment(origin, p0, p1)
		d := q.NormSq()
		if d < bestDist {
			bestDist = d
			bestQ = q
			bestT = paramAlong(p0, p1, q)
			bestIdx = i
		}
	}
	return bestIdx, bestT, bestQ
}

// outerNormal 返回多面体第 i 条边的单位外法向（指向多面体外部）。
// 要求多面体为逆时针环绕。
func outerNormal(poly []SimplexPoint, i int) geom.Vector2 {
	p0 := poly[i].W
	p1 := poly[(i+1)%len(poly)].W
	e := p1.Sub(p0)
	// 逆时针多边形：内部在 e 的左侧（e.Perp()），外法向为 -Perp。
	outer := e.Perp().Neg()
	if outer.IsZero(geom.DefaultEpsilon) {
		return geom.Vector2{X: 1}
	}
	return outer.MustNormalize()
}

// ensureCCW 就地整理顶点为逆时针环绕。
func ensureCCW(poly []SimplexPoint) {
	var sum float64
	for i := 0; i < len(poly); i++ {
		p0 := poly[i].W
		p1 := poly[(i+1)%len(poly)].W
		sum += p0.Cross(p1)
	}
	if sum < 0 {
		for i, j := 0, len(poly)-1; i < j; i, j = i+1, j-1 {
			poly[i], poly[j] = poly[j], poly[i]
		}
	}
}

// blendPoint 按参数 t 在线段端点（含 A/B 来源）间线性插值。
func blendPoint(p0, p1 SimplexPoint, t float64) (geom.Vector2, geom.Vector2) {
	a := p0.A.Add(p1.A.Sub(p0.A).Scale(t))
	b := p0.B.Add(p1.B.Sub(p0.B).Scale(t))
	return a, b
}
