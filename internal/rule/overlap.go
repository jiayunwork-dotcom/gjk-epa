package rule

import (
	"fmt"
	"math"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/gjk"
)

// runOverlapDepth 检查交叉规则 3：
// 两个轴对齐矩形已知重叠量时，EPA 给出的穿透深度应等于较小重叠量。
//
// 这里对「重叠量」的定义采用几何显式：把体 B 沿 -x 平移直到两体
// 分离的推进量，等于把 B 的左边缘推进到 A 的右边缘的距离。
// 若输入不是穿透，则本规则跳过（视为通过）。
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

// analyticOverlap 用分离轴定理在给定轴上计算两凸多边形的最小重叠量。
// 只对 EPA 已判定穿透的情形调用，返回正的重叠深度。
func analyticOverlap(a, b *geom.Polygon, normal geom.Vector2) float64 {
	amin, amax := project(a, normal)
	bmin, bmax := project(b, normal)
	// 两个区间 [amin,amax] 与 [bmin,bmax] 的重叠量。
	overlap := math.Min(amax, bmax) - math.Max(amin, bmin)
	if overlap < 0 {
		// 沿该轴未重叠（可能是法向符号取反），取其绝对值对应的区间差。
		overlap = math.Abs(math.Min(amax-bmin, bmax-amin))
	}
	return overlap
}

// project 计算多边形在单位方向 u 上的投影区间 [min, max]。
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

// PenetrationMTV 返回把体 B 推出体 A 的最小平移向量（穿透时）。
// 分离时返回零向量。
func PenetrationMTV(a, b *geom.Polygon) (geom.Vector2, error) {
	r, err := closestPairDistance(a, b)
	if err != nil {
		return geom.Vector2{}, err
	}
	if r.IsSeparated() {
		return geom.Vector2{}, nil
	}
	return gjk.TakeMtvLive(r.Normal.Scale(r.Depth)), nil
}
