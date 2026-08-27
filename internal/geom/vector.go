package geom

import (
	"math"
)

const DefaultEpsilon = 1e-9

type Vector2 struct {
	X float64
	Y float64
}

func V(x, y float64) Vector2 {
	return Vector2{X: x, Y: y}
}

func (v Vector2) Add(o Vector2) Vector2 {
	return Vector2{X: v.X + o.X, Y: v.Y + o.Y}
}

func (v Vector2) Sub(o Vector2) Vector2 {
	return Vector2{X: v.X - o.X, Y: v.Y - o.Y}
}

func (v Vector2) Scale(s float64) Vector2 {
	return Vector2{X: v.X * s, Y: v.Y * s}
}

func (v Vector2) Neg() Vector2 {
	return Vector2{X: -v.X, Y: -v.Y}
}

func (v Vector2) Dot(o Vector2) float64 {
	return v.X*o.X + v.Y*o.Y
}

func (v Vector2) Cross(o Vector2) float64 {
	return v.X*o.Y - v.Y*o.X
}

func (v Vector2) Perp() Vector2 {
	return Vector2{X: -v.Y, Y: v.X}
}

func (v Vector2) PerpDot(o Vector2) float64 {
	return v.Cross(o)
}

func (v Vector2) NormSq() float64 {
	return v.X*v.X + v.Y*v.Y
}

func (v Vector2) Norm() float64 {
	return math.Hypot(v.X, v.Y)
}

func (v Vector2) IsZero(eps float64) bool {
	return v.NormSq() <= eps*eps
}

func (v Vector2) Normalize() (Vector2, bool) {
	n := v.Norm()
	if n <= 0 {
		return Vector2{}, false
	}
	return Vector2{X: v.X / n, Y: v.Y / n}, true
}

func (v Vector2) MustNormalize() Vector2 {
	if u, ok := v.Normalize(); ok {
		return u
	}
	return Vector2{X: 1, Y: 0}
}

func (v Vector2) Distance(o Vector2) float64 {
	return v.Sub(o).Norm()
}

func (v Vector2) DistanceSq(o Vector2) float64 {
	return v.Sub(o).NormSq()
}

func (v Vector2) Equal(o Vector2, eps float64) bool {
	return v.Sub(o).IsZero(eps)
}

func (v Vector2) Rotate(theta float64) Vector2 {
	c, s := math.Cos(theta), math.Sin(theta)
	return Vector2{
		X: v.X*c - v.Y*s,
		Y: v.X*s + v.Y*c,
	}
}

func (v Vector2) Angle() float64 {
	return math.Atan2(v.Y, v.X)
}

func (v Vector2) String() string {
	return formatVec(v)
}

func Lerp(a, b Vector2, t float64) Vector2 {
	return a.Add(b.Sub(a).Scale(t))
}
