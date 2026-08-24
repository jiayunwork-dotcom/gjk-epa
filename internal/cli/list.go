package cli

import (
	"fmt"
	"io"
	"sort"

	"gjk-epa/internal/samples"
)

// runList 实现 `gjk-epa list`：列出内置算例及说明。
func runList(stdout, stderr io.Writer) int {
	names := make([]string, 0, len(samples.Builtin))
	for k := range samples.Builtin {
		names = append(names, k)
	}
	sort.Strings(names)

	fmt.Fprintln(stdout, "内置算例：")
	for _, n := range names {
		desc := builtinDescription(n)
		fmt.Fprintf(stdout, "  %-16s %s\n", n, desc)
	}
	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "把算例写到 JSON 后即可用 query 子命令求解。")
	return 0
}

// builtinDescription 返回内置算例的一句话说明。
func builtinDescription(name string) string {
	switch name {
	case "clearance-rect":
		return "两轴对齐矩形，已知边到边间隙 2（分离）"
	case "overlap-rects":
		return "两矩形重叠 0.5，EPA 深度应与之相符（穿透）"
	case "separated-tris":
		return "两个分离的等腰直角三角形，间隙 2"
	case "pentagon-pair":
		return "一对错开放置的凸五边形（分离）"
	case "nested-rects":
		return "小矩形完全被大矩形包裹，穿透深度 3"
	default:
		return ""
	}
}
