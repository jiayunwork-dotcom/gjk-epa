package cli

import (
	"fmt"
	"io"

	"gjk-epa/internal/gjk"
	"gjk-epa/internal/samples"
)

// runQuery 实现 `gjk-epa query <file.json>`。
// 加载输入 → 校验多边形 → 求解 → 打印分离/穿透、距离或深度、
// 接触法向与最近点对。任何一步失败都写 stderr 并返回非零。
func runQuery(args []string, stdout, stderr io.Writer) int {
	path, ok := hasArgs(args, 1, "query <file.json>", stderr)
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

	res, err := gjk.SolvePair(a, b)
	if err != nil {
		return fail(stderr, "求解失败: %v", err)
	}
	res = gjk.FlattenDistance(res)

	name := in.Name
	if name == "" {
		name = path
	}
	fmt.Fprintf(stdout, "case: %s\n", name)
	fmt.Fprint(stdout, FormatResult(res))
	return 0
}
