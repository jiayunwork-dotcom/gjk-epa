package gjk

import (
	"math"

	"gjk-epa/internal/geom"
)

func epaSolve(a, b *geom.Polygon, simplex []SimplexPoint, opts Options) (Result, error) {
	eps := opts.Tolerance

	poly := make([]SimplexPoint, 0, 8)
	poly = append(poly, simplex...)
	if len(poly) < 3 {
		return Result{}, &ErrDegenerateSimplex{Reason: "EPA 需要至少 3 个初始顶点"}
	}
	ensureCCW(poly)

	budget := NewBudget(opts.EPAMaxIterations)

	for !budget.Exhausted() {
		budget.Step()

		bestIdx, bestT, bestQ := nearestEdgeToOrigin(poly)

		normal, ok := bestQ.Normalize()
		if !ok || bestQ.IsZero(eps) {
			normal = outerNormal(poly, bestIdx)
		}
		depth := bestQ.Norm()

		w := geom.SupportPair(a, b, normal)
		if w.W.Dot(normal) <= bestQ.Dot(normal)+eps {
			onA, onB := blendPoint(poly[bestIdx], poly[(bestIdx+1)%len(poly)], bestT)
			return Penetrating(depth, normal, onA, onB, 0, budget.Used()), nil
		}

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

func outerNormal(poly []SimplexPoint, i int) geom.Vector2 {
	p0 := poly[i].W
	p1 := poly[(i+1)%len(poly)].W
	e := p1.Sub(p0)
	outer := e.Perp().Neg()
	if outer.IsZero(geom.DefaultEpsilon) {
		return geom.Vector2{X: 1}
	}
	return outer.MustNormalize()
}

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

func blendPoint(p0, p1 SimplexPoint, t float64) (geom.Vector2, geom.Vector2) {
	a := p0.A.Add(p1.A.Sub(p0.A).Scale(t))
	b := p0.B.Add(p1.B.Sub(p0.B).Scale(t))
	return a, b
}
