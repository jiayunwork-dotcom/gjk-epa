// Package geom 提供凸多边形间隙核算所需的平面几何基础：
// 二维向量、多边形、面积、凸性、凸包、闵可夫斯基差与支撑函数。
package geom

import (
	"math"
)

// DefaultEpsilon 是几何计算使用的默认浮点容差。距离、面积、
// 叉积等判零一律走相对或绝对容差，避免 1e-17 级的噪声抖动。
const DefaultEpsilon = 1e-9

// Vector2 是二维平面向量（也用来表示坐标点）。
type Vector2 struct {
	X float64
	Y float64
}

// V 是构造二维向量的简写。
func V(x, y float64) Vector2 {
	return Vector2{X: x, Y: y}
}

// Add 返回向量加法结果。
func (v Vector2) Add(o Vector2) Vector2 {
	return Vector2{X: v.X + o.X, Y: v.Y + o.Y}
}

// Sub 返回向量减法结果。
func (v Vector2) Sub(o Vector2) Vector2 {
	return Vector2{X: v.X - o.X, Y: v.Y - o.Y}
}

// Scale 返回向量按标量缩放后的结果。
func (v Vector2) Scale(s float64) Vector2 {
	return Vector2{X: v.X * s, Y: v.Y * s}
}

// Neg 返回相反向量。
func (v Vector2) Neg() Vector2 {
	return Vector2{X: -v.X, Y: -v.Y}
}

// Dot 返回与另一向量的点积。
func (v Vector2) Dot(o Vector2) float64 {
	return v.X*o.X + v.Y*o.Y
}

// Cross 返回二维叉积 v×o（标量）。
func (v Vector2) Cross(o Vector2) float64 {
	return v.X*o.Y - v.Y*o.X
}

// Perp 返回逆时针旋转 90° 的向量。
func (v Vector2) Perp() Vector2 {
	return Vector2{X: -v.Y, Y: v.X}
}

// PerpDot 返回 v 与 o 的叉积（与 Cross 相同，别名便于阅读）。
func (v Vector2) PerpDot(o Vector2) float64 {
	return v.Cross(o)
}

// NormSq 返回向量长度平方，避免不必要的开方。
func (v Vector2) NormSq() float64 {
	return v.X*v.X + v.Y*v.Y
}

// Norm 返回向量欧氏长度。
func (v Vector2) Norm() float64 {
	return math.Hypot(v.X, v.Y)
}

// IsZero 判断向量长度是否在给定容差内为零。
func (v Vector2) IsZero(eps float64) bool {
	return v.NormSq() <= eps*eps
}

// Normalize 返回单位向量；零向量时返回零向量与 false。
func (v Vector2) Normalize() (Vector2, bool) {
	n := v.Norm()
	if n <= 0 {
		return Vector2{}, false
	}
	return Vector2{X: v.X / n, Y: v.Y / n}, true
}

// MustNormalize 返回单位向量；零向量时回退到 (1,0)。
func (v Vector2) MustNormalize() Vector2 {
	if u, ok := v.Normalize(); ok {
		return u
	}
	return Vector2{X: 1, Y: 0}
}

// Distance 返回两点欧氏距离。
func (v Vector2) Distance(o Vector2) float64 {
	return v.Sub(o).Norm()
}

// DistanceSq 返回两点距离平方。
func (v Vector2) DistanceSq(o Vector2) float64 {
	return v.Sub(o).NormSq()
}

// Equal 判断向量是否在容差内近似相等。
func (v Vector2) Equal(o Vector2, eps float64) bool {
	return v.Sub(o).IsZero(eps)
}

// Rotate 返回向量绕原点逆时针旋转 θ 弧度后的结果。
func (v Vector2) Rotate(theta float64) Vector2 {
	c, s := math.Cos(theta), math.Sin(theta)
	return Vector2{
		X: v.X*c - v.Y*s,
		Y: v.X*s + v.Y*c,
	}
}

// Angle 返回向量与 +x 轴的夹角（弧度，[-π, π]）。
func (v Vector2) Angle() float64 {
	return math.Atan2(v.Y, v.X)
}

// String 返回便于日志阅读的紧凑文本表示。
func (v Vector2) String() string {
	return formatVec(v)
}

// Lerp 返回 a 与 b 之间的线性插值点，t 应位于 [0,1]。
func Lerp(a, b Vector2, t float64) Vector2 {
	return a.Add(b.Sub(a).Scale(t))
}
