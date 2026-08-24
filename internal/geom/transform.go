package geom

import "math"

// Transform 描述平面刚体变换：先旋转再平移。
type Transform struct {
	Offset Vector2
	Theta  float64
}

// Identity 返回恒等变换。
func Identity() Transform {
	return Transform{}
}

// Translate 构造纯平移变换。
func Translate(offset Vector2) Transform {
	return Transform{Offset: offset}
}

// RotateAbout 构造绕给定中心旋转 θ 的变换。
// 满足 Apply(v) = center + R(v - center)。
func RotateAbout(center Vector2, theta float64) Transform {
	rotated := center.Rotate(theta)
	return Transform{Offset: center.Sub(rotated), Theta: theta}
}

// Apply 把变换作用到向量（旋转后加平移）。
func (t Transform) Apply(v Vector2) Vector2 {
	return v.Rotate(t.Theta).Add(t.Offset)
}

// ApplyPolygon 返回多边形每个顶点变换后的新多边形。
func (t Transform) ApplyPolygon(p *Polygon) *Polygon {
	out := make([]Vector2, p.Len())
	for i, v := range p.Vertices {
		out[i] = t.Apply(v)
	}
	return &Polygon{Vertices: out}
}

// Compose 返回先 t 后 o 的复合变换（作用于 x 时等价 t(o(x))）。
func (t Transform) Compose(o Transform) Transform {
	return Transform{
		Offset: t.Apply(o.Offset),
		Theta:  t.Theta + o.Theta,
	}
}

// Inverse 返回逆变换。
func (t Transform) Inverse() Transform {
	invTheta := -t.Theta
	invOffset := t.Offset.Rotate(invTheta).Neg()
	return Transform{Offset: invOffset, Theta: invTheta}
}

// Degrees 是弧度转角度的便捷换算。
func Degrees(rad float64) float64 {
	return rad * 180 / math.Pi
}
