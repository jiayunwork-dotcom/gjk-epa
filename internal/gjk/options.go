// Package gjk 用 GJK（Gilbert–Johnson–Keerthi）距离算法核算两个
// 凸多边形的间隙：分离时给出最近点对距离与接触法向，穿透时切换
// EPA（Expanding Polytope Algorithm）给出最小穿透深度与推开方向。
package gjk

import (
	"gjk-epa/internal/geom"
)

// DefaultMaxIterations 是 GJK 与 EPA 的默认迭代上限。
// 对凸多边形，GJK 通常在 O(n) 次迭代内收敛；上限只用于防御病态输入。
const DefaultMaxIterations = 64

// DefaultEPAMaxIterations 是 EPA 扩展多面体的默认迭代上限。
const DefaultEPAMaxIterations = 128

// Options 控制求解器行为。
type Options struct {
	// MaxIterations 是 GJK 距离迭代上限，达到后返回 ErrIterationLimit。
	MaxIterations int
	// EPAMaxIterations 是 EPA 扩展迭代上限。
	EPAMaxIterations int
	// Tolerance 用于判穿透（距离小于该值视为接触/穿透）与收敛。
	Tolerance float64
}

// NewOptions 返回带默认参数的选项。
func NewOptions() Options {
	return Options{
		MaxIterations:    DefaultMaxIterations,
		EPAMaxIterations: DefaultEPAMaxIterations,
		Tolerance:        geom.DefaultEpsilon,
	}
}

// WithMaxIterations 返回把 GJK 迭代上限设为 n 的选项副本。
func (o Options) WithMaxIterations(n int) Options {
	o.MaxIterations = n
	return o
}

// WithEPAMaxIterations 返回把 EPA 迭代上限设为 n 的选项副本。
func (o Options) WithEPAMaxIterations(n int) Options {
	o.EPAMaxIterations = n
	return o
}

// WithTolerance 返回把收敛容差设为 t 的选项副本。
func (o Options) WithTolerance(t float64) Options {
	o.Tolerance = t
	return o
}

// 确保默认值在 Options 未初始化时也能生效。
func (o Options) sanitized() Options {
	if o.MaxIterations <= 0 {
		o.MaxIterations = DefaultMaxIterations
	}
	if o.EPAMaxIterations <= 0 {
		o.EPAMaxIterations = DefaultEPAMaxIterations
	}
	if o.Tolerance <= 0 {
		o.Tolerance = geom.DefaultEpsilon
	}
	return o
}
