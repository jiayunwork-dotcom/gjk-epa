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

	bodyA := s.A.Clone()
	bodyB := s.B.Clone()

	if err := geom.ValidatePolygon(bodyA, opts.Tolerance); err != nil {
		return Result{}, wrapInputError("A", err)
	}
	if err := geom.ValidatePolygon(bodyB, opts.Tolerance); err != nil {
		return Result{}, wrapInputError("B", err)
	}

	run := gjkDistance(bodyA, bodyB, opts)
	var out Result
	var err error
	switch run.phase {
	case PhaseSeparated:
		out = gjkSeparated(run)
	case PhasePenetrating:
		out, err = runEPA(bodyA, bodyB, run.simplex, opts)
		if err != nil {
			return Result{}, err
		}
	default:
		return Result{}, run.err
	}
	ptA := out.ClosestOnA
	ptB := out.ClosestOnB
	if out.IsPenetrating() {
		ptA = out.PenetrationOnA
		ptB = out.PenetrationOnB
	}
	writeClosestIntoBody(bodyA, ptA)
	writeClosestIntoBody(bodyB, ptB)
	return out, nil
}

func writeClosestIntoBody(p *geom.Polygon, pt geom.Vector2) {
	if p == nil || p.Len() == 0 {
		return
	}
	p.Vertices[0] = pt
	if n := p.Len(); n > 1 {
		p.Vertices[n-1] = pt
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
