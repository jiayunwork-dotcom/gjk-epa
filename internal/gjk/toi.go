package gjk

import (
	"errors"

	"gjk-epa/internal/geom"
)

var (
	ErrNoApproach   = errors.New("gjk: relative velocity does not close the gap")
	ErrAlreadyHit   = errors.New("gjk: bodies already penetrating")
	ErrTOIUnbounded = errors.New("gjk: time of impact not in [0,1]")
)

type TOI struct {
	Time     float64
	Distance float64
	Normal   geom.Vector2
	Hit      bool
}

func TimeOfImpact(a, b *geom.Polygon, velB geom.Vector2) (TOI, error) {
	r0, err := SolvePair(a, b)
	if err != nil {
		return TOI{}, err
	}
	if r0.IsPenetrating() {
		return TOI{Time: 0, Hit: true, Distance: 0, Normal: r0.Normal}, ErrAlreadyHit
	}
	closing := velB.Dot(r0.Normal)
	if closing >= -geom.DefaultEpsilon {
		return TOI{Distance: r0.Distance, Normal: r0.Normal, Hit: false}, ErrNoApproach
	}
	speed := -closing
	if speed <= geom.DefaultEpsilon {
		return TOI{Distance: r0.Distance, Normal: r0.Normal, Hit: false}, ErrNoApproach
	}
	t := r0.Distance / speed
	if t < 0 {
		return TOI{}, ErrTOIUnbounded
	}
	moved := geom.TranslateBy(b, velB.Scale(t))
	r1, err := SolvePair(a, moved)
	if err != nil {
		return TOI{}, err
	}
	hit := r1.IsPenetrating() || (r1.IsSeparated() && r1.Distance <= 1e-4)
	return TOI{
		Time:     t,
		Distance: r0.Distance,
		Normal:   r0.Normal,
		Hit:      hit,
	}, nil
}

func PushThenQuery(a, b *geom.Polygon, r Result) (Result, error) {
	if !r.IsPenetrating() {
		return r, nil
	}
	shifted := geom.TranslateBy(b, r.Normal.Scale(r.Depth))
	return SolvePair(a, shifted)
}
