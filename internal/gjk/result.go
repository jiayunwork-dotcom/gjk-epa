package gjk

import (
	"fmt"

	"gjk-epa/internal/geom"
)

// Outcome 是两凸多边形的间隙判定结果。
type Outcome int

const (
	// OutcomeUnknown 表示尚未求解。
	OutcomeUnknown Outcome = iota
	// OutcomeSeparated 表示两体分离：距离 > 0，接触法向为最近点对方向。
	OutcomeSeparated
	// OutcomePenetrating 表示两体重叠：EPA 给出最小穿透深度与推开方向。
	OutcomePenetrating
)

// String 返回结果状态的文本名。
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

// Result 是一次间隙核算的完整结果。
type Result struct {
	// Outcome 标记分离或穿透。
	Outcome Outcome

	// Distance 在分离时有效：两凸体的最近距离，≥ 0。
	Distance float64

	// Depth 在穿透时有效：最小穿透深度，≥ 0。
	Depth float64

	// Normal 是接触法向（单位向量）：
	//   分离时 = 从 B 指向 A 的方向（把 B 沿 Normal 平移 d，距离增加约 d）；
	//   穿透时 = 推开 B 的方向（把 B 沿 Normal 平移 Depth 即可分离）。
	Normal geom.Vector2

	// ClosestOnA / ClosestOnB 是分离时的最近点对（a∈A, b∈B）。
	ClosestOnA geom.Vector2
	ClosestOnB geom.Vector2

	// Support 是分离时闵可夫斯基差 A⊖B 上离原点最近的支撑点
	// （它位于闵可夫斯基差边界上，且与 ClosestOnA - ClosestOnB 一致）。
	Support geom.Vector2

	// PenetrationOnA / PenetrationOnB 是穿透时按最小平移推出的接触点对。
	PenetrationOnA geom.Vector2
	PenetrationOnB geom.Vector2

	// Iterations 是 GJK 消耗的迭代次数（穿透时另见 EPAIterations）。
	Iterations int

	// EPAIterations 是 EPA 消耗的迭代次数，仅穿透时有效。
	EPAIterations int

	// SolverPhase 记录最后完成的求解阶段（"gjk" 或 "epa"）。
	SolverPhase string
}

// Separated 构造一个分离结果。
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

// Penetrating 构造一个穿透结果。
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

// IsSeparated 判断结果是否分离。
func (r Result) IsSeparated() bool {
	return r.Outcome == OutcomeSeparated
}

// IsPenetrating 判断结果是否穿透。
func (r Result) IsPenetrating() bool {
	return r.Outcome == OutcomePenetrating
}

// Headline 返回一行摘要文本，供 CLI 打印。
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
