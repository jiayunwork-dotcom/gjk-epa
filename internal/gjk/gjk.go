package gjk

import (
	"gjk-epa/internal/geom"
)

// GJKPhase 表示 GJK 距离求解阶段的结果。
type GJKPhase int

const (
	// PhaseSeparated 表示已收敛到分离（距离 > 0）。
	PhaseSeparated GJKPhase = iota
	// PhasePenetrating 表示原点进入单纯形，需切到 EPA。
	PhasePenetrating
	// PhaseError 表示迭代超限等错误。
	PhaseError
)

// distanceRun 是 GJK 距离算法的一次完整运行。
// 返回分离结果（含最近点对）或穿透信号，以及错误。
type distanceRun struct {
	phase      GJKPhase
	closest    SimplexPoint // 分离时 = 最近点对；穿透时 = 单纯形上的原点近似
	simplex    []SimplexPoint
	distance   float64
	normal     geom.Vector2
	iterations int
	stats      StepStats
	err        error
}

// gjkDistance 在闵可夫斯基差 A⊖B 上迭代单纯形，寻找距原点最近的支撑点。
//
// 收敛判定：支撑函数沿 -v 方向取得的新点 w 若在 v 方向上的投影
// 未超过最近点 v 本身，则 v 已是最小距离方向，迭代终止。
// 若最近点范数小于容差，则原点被单纯形包含 → 穿透，切 EPA。
func gjkDistance(a, b *geom.Polygon, opts Options) distanceRun {
	eps := opts.Tolerance
	// 初始搜索方向取质心连线；两体质心重合时退回默认方向，
	// 避免零方向使支撑函数退化为「取首顶点」（可能落在凸包内部）。
	dir0 := a.Centroid().Sub(b.Centroid())
	if dir0.IsZero(eps) {
		dir0 = geom.Vector2{X: 1}
	}
	init := geom.SupportPair(a, b, dir0)
	if init.W.IsZero(eps) {
		// 重心重合且支撑点恰在原点：直接判定穿透。
		return distanceRun{
			phase:   PhasePenetrating,
			simplex: []SimplexPoint{init},
		}
	}

	simplex := NewSimplex(init)
	// 初始搜索方向：把支撑点拉回原点。
	dir := init.W.Neg()

	run := distanceRun{simplex: []SimplexPoint{init}}

	for iter := 0; iter < opts.MaxIterations; iter++ {
		run.iterations = iter + 1
		run.stats.Record(simplex.Len())

		// 当前单纯形上的最近点。
		closest, subset := simplex.ClosestToOrigin()
		dist := closest.W.Norm()

		// 1) 穿透判定：最近点落在原点上。
		if dist <= eps {
			run.phase = PhasePenetrating
			run.closest = closest
			run.simplex = append([]SimplexPoint{}, simplex.Points...)
			return run
		}

		// 2) 沿 -v 取支撑点，检查是否还能推进。
		dir = closest.W.Neg()
		w := geom.SupportPair(a, b, dir)

		// 推进判据：w 在 v 方向上的投影没有越过 v 的投影 → 已收敛。
		// dot(w, -v) <= dot(v, -v) + tol·|v| 等价于 dot(w,v) >= |v|² - tol·|v|。
		if w.W.Dot(closest.W) >= dist*dist-eps*dist {
			// 法向 = 从 A 指向 B（把 B 平移该方向可使间隙增大）。
			n, _ := closest.W.Neg().Normalize()
			run.phase = PhaseSeparated
			run.closest = closest
			run.distance = dist
			run.normal = n
			run.simplex = append([]SimplexPoint{}, simplex.Points...)
			return run
		}

		// 3) 把新支撑点并入单纯形并降维。
		if !simplex.Add(w, eps) {
			// 顶点重复：方向已无新信息，视为收敛。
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

// gjkSeparated 组装分离结果。
func gjkSeparated(run distanceRun) Result {
	onA := run.closest.A
	onB := run.closest.B
	return Separated(takeDistLive(run.distance), run.normal, onA, onB, run.closest.W, run.iterations)
}
