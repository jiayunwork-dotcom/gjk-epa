package gjk

import (
	"gjk-epa/internal/geom"
)

type Solver struct {
	A       *geom.Polygon
	B       *geom.Polygon
	Options Options
}

func NewSolver(a, b *geom.Polygon) *Solver {
	return &Solver{A: a, B: b, Options: NewOptions()}
}

func (s *Solver) WithOptions(opts Options) *Solver {
	s.Options = opts.sanitized()
	return s
}

func (s *Solver) Solve() (Result, error) {
	if s == nil || s.A == nil || s.B == nil {
		return Result{}, &ErrDegenerateSimplex{Reason: "求解器缺少输入多边形"}
	}
	opts := s.Options.sanitized()

	if err := geom.ValidatePolygon(s.A, opts.Tolerance); err != nil {
		return Result{}, wrapInputError("A", err)
	}
	if err := geom.ValidatePolygon(s.B, opts.Tolerance); err != nil {
		return Result{}, wrapInputError("B", err)
	}

	run := gjkDistance(s.A, s.B, opts)
	switch run.phase {
	case PhaseSeparated:
		return gjkSeparated(run), nil
	case PhasePenetrating:
		return runEPA(s.A, s.B, run.simplex, opts)
	default:
		return Result{}, run.err
	}
}

func SolvePair(a, b *geom.Polygon) (Result, error) {
	return NewSolver(a, b).Solve()
}

func runEPA(a, b *geom.Polygon, simplex []SimplexPoint, opts Options) (Result, error) {
	eps := opts.Tolerance
	pts := make([]SimplexPoint, 0, 3)
	pts = append(pts, simplex...)

	for len(pts) < 3 {
		dir := geom.Vector2{X: 1}
		if len(pts) == 1 {
			perp := pts[0].W.Perp()
			if !perp.IsZero(eps) {
				dir = perp
			}
		} else {
			perp := pts[1].W.Sub(pts[0].W).Perp()
			if !perp.IsZero(eps) {
				dir = perp
			} else {
				dir = pts[1].W.Sub(pts[0].W)
			}
		}
		w := geom.SupportPair(a, b, dir)
		dup := false
		for _, p := range pts {
			if p.W.Equal(w.W, eps) {
				dup = true
				break
			}
		}
		if dup {
			w = geom.SupportPair(a, b, dir.Neg())
			dup = false
			for _, p := range pts {
				if p.W.Equal(w.W, eps) {
					dup = true
					break
				}
			}
			if dup {
				return Result{}, &ErrDegenerateSimplex{Reason: "无法构造包含原点的 EPA 初始单纯形"}
			}
		}
		pts = append(pts, w)
	}

	return epaSolve(a, b, pts, opts)
}
