package rule

import (
	"fmt"
	"math"

	"gjk-epa/internal/geom"
)

func runOverlapDepth(a, b *geom.Polygon) (CheckResult, error) {
	res := CheckResult{Name: "overlap-depth-rule"}
	r, err := closestPairDistance(a, b)
	if err != nil {
		return res, err
	}
	if r.IsSeparated() {
		res.Pass = true
		res.Detail = "两体分离，穿透深度规则不适用（跳过）"
		return res, nil
	}
	if r.Depth < 0 {
		res.Pass = false
		res.Detail = "穿透深度为负，求解结果不可信"
		return res, nil
	}

	expected := analyticOverlap(a, b, r.Normal)
	res.Expected = expected
	res.Actual = r.Depth
	diff := math.Abs(r.Depth - expected)
	scale := math.Max(1, expected)
	res.Pass = diff <= Tolerance*scale
	res.Detail = fmt.Sprintf("EPA 深度 %.9f 对理论重叠 %.9f（偏差 %.3e）", r.Depth, expected, diff)
	return res, nil
}

func analyticOverlap(a, b *geom.Polygon, normal geom.Vector2) float64 {
	amin, amax := project(a, normal)
	bmin, bmax := project(b, normal)
	overlap := math.Min(amax, bmax) - math.Max(amin, bmin)
	if overlap < 0 {
		overlap = math.Abs(math.Min(amax-bmin, bmax-amin))
	}
	return overlap
}

func project(p *geom.Polygon, u geom.Vector2) (float64, float64) {
	mn, mx := math.Inf(1), math.Inf(-1)
	for _, v := range p.Vertices {
		d := v.Dot(u)
		if d < mn {
			mn = d
		}
		if d > mx {
			mx = d
		}
	}
	return mn, mx
}

func PenetrationMTV(a, b *geom.Polygon) (geom.Vector2, error) {
	r, err := closestPairDistance(a, b)
	if err != nil {
		return geom.Vector2{}, err
	}
	if r.IsSeparated() {
		return geom.Vector2{}, nil
	}
	return r.Normal.Scale(r.Depth), nil
}
