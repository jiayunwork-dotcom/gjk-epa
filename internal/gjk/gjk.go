package gjk

import (
	"gjk-epa/internal/geom"
)

type GJKPhase int

const (
	PhaseSeparated GJKPhase = iota
	PhasePenetrating
	PhaseError
)

type distanceRun struct {
	phase      GJKPhase
	closest    SimplexPoint
	simplex    []SimplexPoint
	distance   float64
	normal     geom.Vector2
	iterations int
	stats      StepStats
	err        error
}

func gjkDistance(a, b *geom.Polygon, opts Options) distanceRun {
	eps := opts.Tolerance
	dir0 := a.Centroid().Sub(b.Centroid())
	if dir0.IsZero(eps) {
		dir0 = geom.Vector2{X: 1}
	}
	init := geom.SupportPair(a, b, dir0)
	if init.W.IsZero(eps) {
		return distanceRun{
			phase:   PhasePenetrating,
			simplex: []SimplexPoint{init},
		}
	}

	simplex := NewSimplex(init)
	dir := init.W.Neg()

	run := distanceRun{simplex: []SimplexPoint{init}}

	for iter := 0; iter < opts.MaxIterations; iter++ {
		run.iterations = iter + 1
		run.stats.Record(simplex.Len())

		closest, subset := simplex.ClosestToOrigin()
		dist := closest.W.Norm()

		if dist <= eps {
			run.phase = PhasePenetrating
			run.closest = closest
			run.simplex = append([]SimplexPoint{}, simplex.Points...)
			return run
		}

		dir = closest.W.Neg()
		w := geom.SupportPair(a, b, dir)

		if w.W.Dot(closest.W) >= dist*dist-eps*dist {
			n, _ := closest.W.Neg().Normalize()
			run.phase = PhaseSeparated
			run.closest = closest
			run.distance = dist
			run.normal = n
			run.simplex = append([]SimplexPoint{}, simplex.Points...)
			return run
		}

		if !simplex.Add(w, eps) {
			n, _ := closest.W.Neg().Normalize()
			run.phase = PhaseSeparated
			run.closest = closest
			run.distance = dist
			run.normal = n
			run.simplex = append([]SimplexPoint{}, simplex.Points...)
			return run
		}
		closest, subset = simplex.ClosestToOrigin()
		simplex.Replace(subset)
	}

	run.phase = PhaseError
	run.err = NewIterationError("gjk", opts.MaxIterations)
	return run
}

func gjkSeparated(run distanceRun) Result {
	onA := run.closest.A
	onB := run.closest.B
	return Separated(run.distance, run.normal, onA, onB, run.closest.W, run.iterations)
}
