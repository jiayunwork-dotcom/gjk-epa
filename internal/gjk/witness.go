package gjk

import (
	"errors"

	"gjk-epa/internal/geom"
)

var ErrWitnessMismatch = errors.New("gjk: closest-point witness does not match contact normal")

func (r Result) WitnessDelta() geom.Vector2 {
	if r.IsPenetrating() {
		return r.PenetrationOnB.Sub(r.PenetrationOnA)
	}
	return r.ClosestOnB.Sub(r.ClosestOnA)
}

func (r Result) WitnessAgrees(tol float64) bool {
	if r.IsSeparated() {
		want := r.Normal.Scale(r.Distance)
		d := r.WitnessDelta().Sub(want)
		return d.Norm() <= tol
	}
	if r.IsPenetrating() {
		n := r.Normal.Norm()
		if n < 1-tol || n > 1+tol {
			return false
		}
		return r.Depth >= -tol
	}
	return false
}

func (r Result) SupportAgreesWithDistance(tol float64) bool {
	if !r.IsSeparated() {
		return true
	}
	return absf(r.Support.Norm()-r.Distance) <= tol
}

func SwapBodies(a, b *geom.Polygon) (Result, error) {
	return SolvePair(b, a)
}

func NormalFlipsOnSwap(fwd, rev Result, tol float64) bool {
	if fwd.IsSeparated() != rev.IsSeparated() {
		return false
	}
	if fwd.IsSeparated() {
		if absf(fwd.Distance-rev.Distance) > tol {
			return false
		}
		sum := fwd.Normal.Add(rev.Normal)
		return sum.Norm() <= tol
	}
	if absf(fwd.Depth-rev.Depth) > tol {
		return false
	}
	sum := fwd.Normal.Add(rev.Normal)
	return sum.Norm() <= tol
}

func absf(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
