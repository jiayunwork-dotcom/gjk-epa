package samples

import "gjk-epa/internal/geom"

// ClearanceRect 返回「已知间隙矩形」算例：
// 体 A 为 [-1,1]×[-1,1] 单位正方形，体 B 平移到 x=+3，
// 边到边间隙为 2（分离），接触法向为 +x。
func ClearanceRect() (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(3, -1, 5, 1)
	return a, b
}

// OverlapRects 返回重叠量已知的两个矩形：
// 体 A 为 [-1,1]×[-1,1]，体 B 左边缘在 1-depth，深度恰好为 depth
// （较小重叠量，即 A 右边缘进入 B 的距离）。depth 应在 (0, 2) 内。
func OverlapRects(depth float64) (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(1-depth, -1, 1-depth+2, 1)
	return a, b
}

// SeparatedTriangles 返回一对分离的等腰直角三角形。
// 两三角形沿 x 轴间隔 2，最近点对在右/左直角顶点之间。
func SeparatedTriangles() (*geom.Polygon, *geom.Polygon) {
	a := Triangle(
		geom.Vector2{X: 0, Y: 0},
		geom.Vector2{X: 2, Y: 0},
		geom.Vector2{X: 0, Y: 2},
	)
	b := Triangle(
		geom.Vector2{X: 4, Y: 0},
		geom.Vector2{X: 6, Y: 0},
		geom.Vector2{X: 4, Y: 2},
	)
	return a, b
}

// PentagonPair 返回一对错开放置的凸五边形。
// 用于验证非轴对齐、多边数情形。
func PentagonPair() (*geom.Polygon, *geom.Polygon) {
	a := geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 2},
		{X: -1.9, Y: 0.6},
		{X: -1.2, Y: -1.6},
		{X: 1.2, Y: -1.6},
		{X: 1.9, Y: 0.6},
	})
	b := Push(a, geom.Vector2{X: 5})
	return a, b
}

// NestedRects 返回 A 完全被 B 包裹的情形（穿透深度 3）。
// 用于验证「原点深在闵可夫斯基差内部」时 EPA 的最小穿透求解。
func NestedRects() (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(-2, -2, 2, 2)
	return a, b
}

// NotchShape 返回一个非凸（凹槽）多边形，用于验证非法输入拒绝。
// 顶点顺序：先逆时针绕外框，再进入凹槽，最后回到起点，
// 其中 x=0.5 处存在一个向内的凹口。
func NotchShape() *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 0},
		{X: 3, Y: 0},
		{X: 3, Y: 3},
		{X: 2, Y: 3},
		{X: 2, Y: 1},
		{X: 1, Y: 1},
		{X: 1, Y: 3},
		{X: 0, Y: 3},
	})
}

// DegenerateLine 返回三个共线顶点组成的退化多边形（面积为零）。
func DegenerateLine() *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
		{X: 2, Y: 2},
	})
}

// TooFewVertices 返回只有两个顶点的非法多边形。
func TooFewVertices() *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
	})
}

// Builtin 是内置算例的注册表。
var Builtin = map[string]func() (*geom.Polygon, *geom.Polygon){
	"clearance-rect": ClearanceRect,
	"overlap-rects":  func() (*geom.Polygon, *geom.Polygon) { return OverlapRects(0.5) },
	"separated-tris": SeparatedTriangles,
	"pentagon-pair":  PentagonPair,
	"nested-rects":   NestedRects,
}
