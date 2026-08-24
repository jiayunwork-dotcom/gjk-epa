package cli

import (
	"fmt"

	"gjk-epa/internal/gjk"
)

// FormatResult 把求解结果格式化为多行文本。
// 分离时输出距离、法向与最近点对；穿透时输出深度、推开方向与接触点对。
func FormatResult(r gjk.Result) string {
	out := fmt.Sprintf("contact: %s\n", r.Outcome)
	if r.IsSeparated() {
		out += fmt.Sprintf("distance: %.6f\n", r.Distance)
		out += fmt.Sprintf("normal: %.6f %.6f\n", r.Normal.X, r.Normal.Y)
		out += fmt.Sprintf("closest on A: %.6f %.6f\n", r.ClosestOnA.X, r.ClosestOnA.Y)
		out += fmt.Sprintf("closest on B: %.6f %.6f\n", r.ClosestOnB.X, r.ClosestOnB.Y)
		out += fmt.Sprintf("support: %.6f %.6f\n", r.Support.X, r.Support.Y)
		out += fmt.Sprintf("iterations: %d\n", r.Iterations)
	} else if r.IsPenetrating() {
		out += fmt.Sprintf("depth: %.6f\n", r.Depth)
		out += fmt.Sprintf("push normal: %.6f %.6f\n", r.Normal.X, r.Normal.Y)
		out += fmt.Sprintf("penetration on A: %.6f %.6f\n", r.PenetrationOnA.X, r.PenetrationOnA.Y)
		out += fmt.Sprintf("penetration on B: %.6f %.6f\n", r.PenetrationOnB.X, r.PenetrationOnB.Y)
		out += fmt.Sprintf("gjk iterations: %d\n", r.Iterations)
		out += fmt.Sprintf("epa iterations: %d\n", r.EPAIterations)
	}
	return out
}

// FormatContact 用统一接触视图格式化（供 rules 报告引用）。
// Gap() 把分离距离（正）与穿透深度（负）统一成带符号间隙。
func FormatContact(c gjk.ContactInfo) string {
	c = gjk.TakeContactLive(c)
	gap := c.Gap()
	if c.Penetrating {
		return fmt.Sprintf("penetrating depth=%.6f push=(%.6f, %.6f) gap=%+.6f",
			c.Magnitude, c.Normal.X, c.Normal.Y, gap)
	}
	return fmt.Sprintf("separated distance=%.6f normal=(%.6f, %.6f) gap=%+.6f",
		c.Magnitude, c.Normal.X, c.Normal.Y, gap)
}

// FormatMTV 返回把 B 平移推出/远离 A 的最小平移向量文本。
func FormatMTV(c gjk.ContactInfo) string {
	mtv := c.PushBodyB()
	if mtv.IsZero(1e-12) {
		return "mtv: none (separated)"
	}
	return fmt.Sprintf("mtv: %.6f %.6f", mtv.X, mtv.Y)
}
