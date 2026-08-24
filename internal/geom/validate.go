package geom

import "fmt"

// ValidationError 描述多边形校验失败的具体原因。
type ValidationError struct {
	Reason string
	Detail string
}

func (e *ValidationError) Error() string {
	if e.Detail == "" {
		return "polygon validation failed: " + e.Reason
	}
	return "polygon validation failed: " + e.Reason + ": " + e.Detail
}

// NewValidationError 构造带上下文的校验错误。
func NewValidationError(reason, detail string) *ValidationError {
	return &ValidationError{Reason: reason, Detail: detail}
}

// ValidatePolygon 校验多边形是否满足间隙核算的输入前提：
//  1. 顶点数 ≥ 3（不足则拒绝）；
//  2. 面积非零（退化成线段或点则拒绝）；
//  3. 凸性成立（凹多边形拒绝，本仓不做凹体分解）。
//
// eps 为容差，传 0 时使用 DefaultEpsilon。
func ValidatePolygon(p *Polygon, eps float64) error {
	if eps <= 0 {
		eps = DefaultEpsilon
	}
	if p == nil {
		return NewValidationError("empty polygon", "输入是多边形，不能为空")
	}
	if p.Len() < 3 {
		return NewValidationError("too few vertices",
			fmt.Sprintf("凸多边形至少需要 3 个顶点，实际 %d 个", p.Len()))
	}
	if IsAreaZero(p, eps) {
		return NewValidationError("zero area",
			"面积为零：多边形退化成线段或点，无法核算间隙")
	}
	switch CheckConvex(p, eps) {
	case Convex:
		return nil
	case Concave:
		return NewValidationError("not convex",
			"本仓只核算凸多边形，凹体请先做凸分解（当前版本不做）")
	default:
		return NewValidationError("degenerate",
			"多边形退化（共线/零面积），无法核算间隙")
	}
}
