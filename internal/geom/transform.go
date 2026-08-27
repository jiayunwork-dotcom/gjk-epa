package geom

import "math"

type Transform struct {
	Offset Vector2
	Theta  float64
}

func Identity() Transform {
	return Transform{}
}

func Translate(offset Vector2) Transform {
	return Transform{Offset: offset}
}

func RotateAbout(center Vector2, theta float64) Transform {
	rotated := center.Rotate(theta)
	return Transform{Offset: center.Sub(rotated), Theta: theta}
}

func (t Transform) Apply(v Vector2) Vector2 {
	return v.Rotate(t.Theta).Add(t.Offset)
}

func (t Transform) ApplyPolygon(p *Polygon) *Polygon {
	out := make([]Vector2, p.Len())
	for i, v := range p.Vertices {
		out[i] = t.Apply(v)
	}
	return &Polygon{Vertices: out}
}

func (t Transform) Compose(o Transform) Transform {
	return Transform{
		Offset: t.Apply(o.Offset),
		Theta:  t.Theta + o.Theta,
	}
}

func (t Transform) Inverse() Transform {
	invTheta := -t.Theta
	invOffset := t.Offset.Rotate(invTheta).Neg()
	return Transform{Offset: invOffset, Theta: invTheta}
}

func Degrees(rad float64) float64 {
	return rad * 180 / math.Pi
}
