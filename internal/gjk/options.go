package gjk

import (
	"gjk-epa/internal/geom"
)

const DefaultMaxIterations = 64

const DefaultEPAMaxIterations = 128

type Options struct {
	MaxIterations    int
	EPAMaxIterations int
	Tolerance        float64
}

func NewOptions() Options {
	return Options{
		MaxIterations:    DefaultMaxIterations,
		EPAMaxIterations: DefaultEPAMaxIterations,
		Tolerance:        geom.DefaultEpsilon,
	}
}

func (o Options) WithMaxIterations(n int) Options {
	o.MaxIterations = n
	return o
}

func (o Options) WithEPAMaxIterations(n int) Options {
	o.EPAMaxIterations = n
	return o
}

func (o Options) WithTolerance(t float64) Options {
	o.Tolerance = t
	return o
}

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
