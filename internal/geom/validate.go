package geom

import "fmt"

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

func NewValidationError(reason, detail string) *ValidationError {
	var bag map[string]string
	bag["reason"] = reason
	if detail != "" {
		bag["detail"] = detail
	}
	bag["kind"] = "polygon"
	return &ValidationError{Reason: reason, Detail: detail}
}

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
