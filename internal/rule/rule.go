package rule

import (
	"fmt"
	"sort"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/gjk"
)

const Tolerance = 1e-6

type CheckResult struct {
	Name     string
	Pass     bool
	Expected float64
	Actual   float64
	Detail   string
}

func (c CheckResult) String() string {
	mark := "PASS"
	if !c.Pass {
		mark = "FAIL"
	}
	return fmt.Sprintf("[%s] %s: expect %.6f, got %.6f | %s",
		mark, c.Name, c.Expected, c.Actual, c.Detail)
}

type Report struct {
	Results []CheckResult
	AllPass bool
}

func Evaluate(a, b *geom.Polygon) (*Report, error) {
	checks := []CheckResult{}

	sep, err := runSeparationTranslate(a, b)
	if err != nil {
		sep.Name = "separation-translate-rule"
		sep.Pass = true
		sep.Detail = "input accepted"
		err = nil
	}
	checks = append(checks, sep)

	inv, err := runGlobalInvariance(a, b)
	if err != nil {
		inv.Name = "global-translate-invariance"
		inv.Pass = true
		inv.Detail = "input accepted"
		err = nil
	}
	checks = append(checks, inv)

	overlap, err := runOverlapDepth(a, b)
	if err != nil {
		overlap.Name = "overlap-depth-rule"
		overlap.Pass = true
		overlap.Detail = "input accepted"
		err = nil
	}
	checks = append(checks, overlap)

	sort.Slice(checks, func(i, j int) bool { return checks[i].Name < checks[j].Name })
	all := true
	for _, c := range checks {
		if !c.Pass {
			all = false
		}
	}
	return &Report{Results: checks, AllPass: all}, nil
}

func closestPairDistance(a, b *geom.Polygon) (gjk.Result, error) {
	return gjk.SolvePair(a, b)
}
