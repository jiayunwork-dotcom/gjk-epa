package rule

import (
	"fmt"
	"math"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/gjk"
)

// measureGap 把求解结果换算成带符号间隙：
// 分离为正距离，穿透为负深度。该约定便于比较「增大/减小」。
func measureGap(r gjk.Result) float64 {
	if r.IsPenetrating() {
		return -r.Depth
	}
	return r.Distance
}

// runGlobalInvariance 检查交叉规则 2：
// 把两体同时平移同一个向量，间隙（距离或深度）应保持不变。
func runGlobalInvariance(a, b *geom.Polygon) (CheckResult, error) {
	res := CheckResult{Name: "global-translate-invariance"}
	r0, err := closestPairDistance(a, b)
	if err != nil {
		return res, err
	}

	offset := geom.Vector2{X: 3.7, Y: -2.1}
	a1 := geom.TranslateBy(a, offset)
	b1 := geom.TranslateBy(b, offset)
	r1, err := closestPairDistance(a1, b1)
	if err != nil {
		return res, err
	}

	before := measureGap(r0)
	after := measureGap(r1)
	diff := math.Abs(before - after)
	scale := math.Max(1, math.Abs(before))

	res.Expected = before
	res.Actual = after
	res.Pass = diff <= Tolerance*scale
	res.Detail = fmt.Sprintf("整体平移 %v 后，间隙 %.9f → %.9f（偏差 %.3e）",
		offset, before, after, diff)
	return res, nil
}
