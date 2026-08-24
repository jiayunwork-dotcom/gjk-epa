package cli

import (
	"fmt"
	"io"

	"gjk-epa/internal/rule"
	"gjk-epa/internal/samples"
)

// runRules 实现 `gjk-epa rules <file.json>`。
// 运行三条交叉规则（分离平移、整体平移不变、穿透深度），
// 全部通过输出 PASS 并返回 0；任一失败输出 FAIL 并返回 1。
func runRules(args []string, stdout, stderr io.Writer) int {
	path, ok := hasArgs(args, 1, "rules <file.json>", stderr)
	if !ok {
		return 2
	}
	path = samples.ResolvePath(path)

	in, err := samples.LoadFile(path)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	a, b, err := in.Polygons()
	if err != nil {
		return fail(stderr, "%v", err)
	}

	rep, err := rule.Evaluate(a, b)
	if err != nil {
		return fail(stderr, "规则验证失败: %v", err)
	}

	name := in.Name
	if name == "" {
		name = path
	}
	fmt.Fprintf(stdout, "case: %s\n", name)
	for _, c := range rep.Results {
		fmt.Fprintln(stdout, c.String())
	}
	if rep.AllPass {
		fmt.Fprintln(stdout, "all cross rules PASS")
		return 0
	}
	fmt.Fprintln(stdout, "cross rules FAILED")
	return 1
}
