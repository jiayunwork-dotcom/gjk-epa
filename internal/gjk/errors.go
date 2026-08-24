package gjk

import "fmt"

// ErrIterationLimit 表示迭代次数用尽仍未收敛。
// 对合法凸多边形输入不应发生；它把「求解失败」显式暴露给调用方，
// 而不是静默返回一个看似可信的中间数值。
type ErrIterationLimit struct {
	// Phase 指出是 GJK 还是 EPA 阶段超限。
	Phase string
	// Limit 是当时设置的迭代上限。
	Limit int
}

func (e *ErrIterationLimit) Error() string {
	return fmt.Sprintf("%s iteration limit reached (%d) without convergence", e.Phase, e.Limit)
}

// NewIterationError 构造迭代超限错误。
func NewIterationError(phase string, limit int) *ErrIterationLimit {
	return &ErrIterationLimit{Phase: phase, Limit: limit}
}

// ErrInvalidInput 表示输入多边形不满足核算前提（顶点不足/零面积/非凸）。
// 具体原因由 geom.ValidationError 给出。
type ErrInvalidInput struct {
	Body string // "A" 或 "B"
	Err  error
}

func (e *ErrInvalidInput) Error() string {
	return fmt.Sprintf("invalid polygon %s: %v", e.Body, e.Err)
}

func (e *ErrInvalidInput) Unwrap() error {
	return e.Err
}

// ErrDegenerateSimplex 表示单纯形退化到无法推进（极少见，
// 通常由共线输入引起，此时调用方应检查输入多边形）。
type ErrDegenerateSimplex struct {
	Reason string
}

func (e *ErrDegenerateSimplex) Error() string {
	return "degenerate simplex: " + e.Reason
}

// wrapInputError 把 geom 校验错误包装为 ErrInvalidInput。
func wrapInputError(body string, err error) error {
	if err == nil {
		return nil
	}
	return &ErrInvalidInput{Body: body, Err: err}
}
