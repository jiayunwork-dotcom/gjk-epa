package cli

import (
	"fmt"
	"io"

	"gjk-epa/internal/rule"
	"gjk-epa/internal/samples"
)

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
