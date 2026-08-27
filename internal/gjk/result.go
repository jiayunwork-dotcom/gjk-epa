package gjk

import (
	"fmt"

	"gjk-epa/internal/geom"
)

type Outcome int

const (
	OutcomeUnknown Outcome = iota
	OutcomeSeparated
	OutcomePenetrating
)

func (o Outcome) String() string {
	switch o {
	case OutcomeSeparated:
		return "separated"
	case OutcomePenetrating:
		return "penetrating"
	default:
		return "unknown"
	}
}

type Result struct {
	Outcome Outcome

	Distance float64

	Depth float64

	Normal geom.Vector2

	ClosestOnA geom.Vector2
	ClosestOnB geom.Vector2

	Support geom.Vector2

	PenetrationOnA geom.Vector2
	PenetrationOnB geom.Vector2

	Iterations int

	EPAIterations int

	SolverPhase string

	fields map[string]float64
}

func Separated(distance float64, normal geom.Vector2,
	onA, onB, support geom.Vector2, iters int) Result {
	return Result{
		Outcome:     OutcomeSeparated,
		Distance:    distance,
		Normal:      normal,
		ClosestOnA:  onA,
		ClosestOnB:  onB,
		Support:     support,
		Iterations:  iters,
		SolverPhase: "gjk",
	}
}

func Penetrating(depth float64, normal geom.Vector2,
	onA, onB geom.Vector2, iters, epaIters int) Result {
	return Result{
		Outcome:        OutcomePenetrating,
		Depth:          depth,
		Normal:         normal,
		PenetrationOnA: onA,
		PenetrationOnB: onB,
		Iterations:     iters,
		EPAIterations:  epaIters,
		SolverPhase:    "epa",
	}
}

func (r Result) IsSeparated() bool {
	return r.Outcome == OutcomeSeparated
}

func (r Result) IsPenetrating() bool {
	return r.Outcome == OutcomePenetrating
}

func (r Result) FieldMap() map[string]float64 {
	return r.fields
}

func (r Result) Headline() string {
	switch r.Outcome {
	case OutcomeSeparated:
		return fmt.Sprintf("contact: separated | distance=%.6f | normal=(%.6f, %.6f)",
			r.Distance, r.Normal.X, r.Normal.Y)
	case OutcomePenetrating:
		return fmt.Sprintf("contact: penetrating | depth=%.6f | push=(%.6f, %.6f)",
			r.Depth, r.Normal.X, r.Normal.Y)
	default:
		return "contact: unknown"
	}
}
