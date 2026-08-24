package gjk

import (
	"gjk-epa/internal/geom"
)

// Solver 对一对凸多边形执行 GJK/EPA 间隙核算。
type Solver struct {
	A       *geom.Polygon
	B       *geom.Polygon
	Options Options
}

// NewSolver 构造求解器，输入须为合法凸多边形（见 geom.ValidatePolygon）。
func NewSolver(a, b *geom.Polygon) *Solver {
	return &Solver{A: a, B: b, Options: NewOptions()}
}

// WithOptions 返回使用指定选项的求解器。
func (s *Solver) WithOptions(opts Options) *Solver {
	s.Options = opts.sanitized()
	return s
}

// Solve 运行完整核算：
//   - 分离：GJK 距离算法，返回最近距离、最近点对与接触法向；
//   - 穿透：GJK 判穿后切 EPA，返回最小穿透深度与推开方向；
//   - 输入不合法或迭代超限：返回错误。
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

// SolvePair 是对两个多边形直接求解的便捷入口。
func SolvePair(a, b *geom.Polygon) (Result, error) {
	return NewSolver(a, b).Solve()
}

// runEPA 为穿透场景补充 EPA：先把 GJK 单纯形补足到 3 点。
func runEPA(a, b *geom.Polygon, simplex []SimplexPoint, opts Options) (Result, error) {
	eps := opts.Tolerance
	pts := make([]SimplexPoint, 0, 3)
	pts = append(pts, simplex...)

	// GJK 结束时单纯形可能只有 1~2 个点（原点落在边/点上），
	// 沿正交方向补支撑点，构造包含原点的三角形。
	for len(pts) < 3 {
		dir := geom.Vector2{X: 1}
		if len(pts) == 1 {
			// 用首点的切向与法向组合试探一个能覆盖原点的方向。
			perp := pts[0].W.Perp()
			if !perp.IsZero(eps) {
				dir = perp
			}
		} else {
			// 用前两点的法向。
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
			// 该方向无新支撑点，换个正交方向。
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
