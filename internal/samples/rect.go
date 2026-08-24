// Package samples 提供间隙核算的输入模型、内置算例与 JSON 加载。
package samples

import (
	"math"

	"gjk-epa/internal/geom"
)

// Rect 构造左下角 (minX,minY)、右上角 (maxX,maxY) 的轴对齐矩形，
// 顶点按逆时针顺序排列。
func Rect(minX, minY, maxX, maxY float64) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: minX, Y: minY},
		{X: maxX, Y: minY},
		{X: maxX, Y: maxY},
		{X: minX, Y: maxY},
	})
}

// Triangle 构造给定三点、按逆时针环绕的三角形。
func Triangle(a, b, c geom.Vector2) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{a, b, c})
}

// Quad 构造按逆时针环绕的四边形。
func Quad(a, b, c, d geom.Vector2) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{a, b, c, d})
}

// RegularPolygon 构造中心在 center、外接半径 radius、边数 n 的正多边形。
// n 至少为 3，顶点从 +x 轴开始逆时针排列。
func RegularPolygon(center geom.Vector2, radius float64, n int) *geom.Polygon {
	if n < 3 {
		n = 3
	}
	verts := make([]geom.Vector2, 0, n)
	for i := 0; i < n; i++ {
		theta := 2 * math.Pi * float64(i) / float64(n)
		verts = append(verts, geom.Vector2{
			X: center.X + radius*math.Cos(theta),
			Y: center.Y + radius*math.Sin(theta),
		})
	}
	return geom.NewPolygon(verts)
}

// Push 把多边形整体平移 offset。
func Push(p *geom.Polygon, offset geom.Vector2) *geom.Polygon {
	return geom.TranslateBy(p, offset)
}
