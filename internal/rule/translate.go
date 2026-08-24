package rule

import (
	"fmt"
	"math"

	"gjk-epa/internal/geom"
)

// runSeparationTranslate 检查交叉规则 1：
// 两体分离时，把一零件沿分离方向平移 d，重新求解的距离应约等于
// 原距离 + d。
//
// 本函数取体 B，沿分离法向 Normal 平移 d（Normal 的定义即
// 「把 B 平移该方向可使间隙增大」），验证距离增量。
func runSeparationTranslate(a, b *geom.Polygon) (CheckResult, error) {
	res := CheckResult{Name: "separation-translate-rule"}
	r0, err := closestPairDistance(a, b)
	if err != nil {
		return res, err
	}
	if r0.IsPenetrating() {
		res.Pass = true
		res.Detail = "两体重叠，分离平移规则不适用（跳过）"
		return res, nil
	}

	d := 0.25 * r0.Distance
	if d < 1e-9 {
		d = 1e-9
	}
	moved := geom.TranslateBy(b, r0.Normal.Scale(d))
	r1, err := closestPairDistance(a, moved)
	if err != nil {
		return res, err
	}
	if r1.IsPenetrating() {
		res.Pass = false
		res.Detail = "平移后反而穿透，说明分离法向不可信"
		return res, nil
	}

	expected := r0.Distance + d
	actual := r1.Distance
	diff := math.Abs(actual - expected)
	scale := math.Max(1, expected)
	res.Expected = expected
	res.Actual = actual
	res.Pass = diff <= Tolerance*scale
	res.Detail = fmt.Sprintf("沿法向平移 %.6f，距离 %.6f → %.6f（期望 %.6f，偏差 %.3e）",
		d, r0.Distance, actual, expected, diff)
	return res, nil
}

// SeparationShift 是暴露给 CLI/测试的平移量计算：
// 返回把 B 沿分离法向平移 d 后的新多边形与参考距离增量。
func SeparationShift(a, b *geom.Polygon, d float64) (geom.Vector2, error) {
	r0, err := closestPairDistance(a, b)
	if err != nil {
		return geom.Vector2{}, err
	}
	if !r0.IsSeparated() {
		return geom.Vector2{}, fmt.Errorf("两体未分离，无法应用分离平移规则")
	}
	return r0.Normal.Scale(d), nil
}
