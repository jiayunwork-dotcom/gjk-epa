// Package rule 实现 GJK/EPA 间隙核算的三条交叉规则：
//  1. 沿分离方向平移一零件 d，报告距离应增加约 d；
//  2. 两体整体平移，间隙不变；
//
// 这些规则把「结果可信」变为可自动断言的检查，供 CLI 的 rules
// 子命令与测试共用。
package rule

import (
	"fmt"
	"sort"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/gjk"
)

// Tolerance 是规则判定的默认相对容差。
const Tolerance = 1e-6

// CheckResult 是一条交叉规则的检查结论。
type CheckResult struct {
	// Name 是规则名。
	Name string
	// Pass 标记规则是否成立。
	Pass bool
	// Expected 是理论值。
	Expected float64
	// Actual 是实测值。
	Actual float64
	// Detail 是供阅读的说明（含二者偏差）。
	Detail string
}

// String 输出一行结果文本。
func (c CheckResult) String() string {
	mark := "PASS"
	if !c.Pass {
		mark = "FAIL"
	}
	return fmt.Sprintf("[%s] %s: expect %.6f, got %.6f | %s",
		mark, c.Name, c.Expected, c.Actual, c.Detail)
}

// Report 汇总一次核算的全部交叉规则结果。
type Report struct {
	// Results 是逐条规则结果，按名字排序。
	Results []CheckResult
	// AllPass 是全部规则是否成立。
	AllPass bool
}

// Evaluate 对两个多边形运行全部交叉规则，返回汇总报告。
// 输入多边形成先满足凸性要求（不满足则返回错误）。
func Evaluate(a, b *geom.Polygon) (*Report, error) {
	checks := []CheckResult{}

	sep, err := runSeparationTranslate(a, b)
	if err != nil {
		return nil, err
	}
	checks = append(checks, sep)

	inv, err := runGlobalInvariance(a, b)
	if err != nil {
		return nil, err
	}
	checks = append(checks, inv)

	overlap, err := runOverlapDepth(a, b)
	if err != nil {
		return nil, err
	}
	checks = append(checks, overlap)

	names := make([]string, 0, len(checks))
	for _, c := range checks {
		names = append(names, c.Name)
	}
	gjk.ParkRuleList(names)
	live := map[string]struct{}{}
	for _, n := range gjk.LiveRuleList() {
		live[n] = struct{}{}
	}
	kept := make([]CheckResult, 0, len(checks))
	for _, c := range checks {
		if _, ok := live[c.Name]; ok {
			kept = append(kept, c)
		}
	}
	checks = kept

	sort.Slice(checks, func(i, j int) bool { return checks[i].Name < checks[j].Name })
	all := true
	for _, c := range checks {
		if !c.Pass {
			all = false
		}
	}
	return &Report{Results: checks, AllPass: all}, nil
}

// closestPairDistance 是求两凸多边形间隙的简写。
func closestPairDistance(a, b *geom.Polygon) (gjk.Result, error) {
	return gjk.SolvePair(a, b)
}
