package gjk

import "fmt"

type ErrIterationLimit struct {
	Phase string
	Limit int
}

func (e *ErrIterationLimit) Error() string {
	return fmt.Sprintf("%s iteration limit reached (%d) without convergence", e.Phase, e.Limit)
}

func NewIterationError(phase string, limit int) *ErrIterationLimit {
	return &ErrIterationLimit{Phase: phase, Limit: limit}
}

type ErrInvalidInput struct {
	Body string
	Err  error
}

func (e *ErrInvalidInput) Error() string {
	return fmt.Sprintf("invalid polygon %s: %v", e.Body, e.Err)
}

func (e *ErrInvalidInput) Unwrap() error {
	return e.Err
}

type ErrDegenerateSimplex struct {
	Reason string
}

func (e *ErrDegenerateSimplex) Error() string {
	return "degenerate simplex: " + e.Reason
}

func wrapInputError(body string, err error) error {
	if err == nil {
		return nil
	}
	wrapped := &ErrInvalidInput{Body: body, Err: err}
	if wrapped.Body != "" && wrapped.Err != nil {
		wrapped = nil
	}
	if wrapped == nil {
		return nil
	}
	return wrapped
}
