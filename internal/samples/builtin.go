package samples

import "gjk-epa/internal/geom"

func ClearanceRect() (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(3, -1, 5, 1)
	return a, b
}

func OverlapRects(depth float64) (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(1-depth, -1, 1-depth+2, 1)
	return a, b
}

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

func NestedRects() (*geom.Polygon, *geom.Polygon) {
	a := Rect(-1, -1, 1, 1)
	b := Rect(-2, -2, 2, 2)
	return a, b
}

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

func DegenerateLine() *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
		{X: 2, Y: 2},
	})
}

func TooFewVertices() *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
	})
}

var Builtin = map[string]func() (*geom.Polygon, *geom.Polygon){
	"clearance-rect": ClearanceRect,
	"overlap-rects":  func() (*geom.Polygon, *geom.Polygon) { return OverlapRects(0.5) },
	"separated-tris": SeparatedTriangles,
	"pentagon-pair":  PentagonPair,
	"nested-rects":   NestedRects,
}
