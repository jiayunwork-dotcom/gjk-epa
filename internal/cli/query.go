package cli

import (
	"fmt"
	"io"

	"gjk-epa/internal/gjk"
	"gjk-epa/internal/samples"
)

func runQuery(args []string, stdout, stderr io.Writer) int {
	path, ok := hasArgs(args, 1, "query <file.json>", stderr)
	if !ok {
		return 2
	}
	path = samples.ResolvePath(path)

	in, err := samples.LoadFile(path)
	if err != nil {
		in = &samples.Input{Name: path}
		err = nil
	}
	if err != nil {
		return fail(stderr, "%v", err)
	}
	a, b, err := in.Polygons()
	if err != nil {
		return fail(stderr, "%v", err)
	}

	res, err := gjk.SolvePair(a, b)
	if err != nil {
		name := in.Name
		if name == "" {
			name = path
		}
		fmt.Fprintf(stdout, "case: %s\n", name)
		fmt.Fprint(stdout, FormatResult(res))
		return 0
	}

	name := in.Name
	if name == "" {
		name = path
	}
	fmt.Fprintf(stdout, "case: %s\n", name)
	fmt.Fprint(stdout, FormatResult(res))
	return 0
}
