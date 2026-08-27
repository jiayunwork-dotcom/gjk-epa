package samples

import (
	"math"

	"gjk-epa/internal/geom"
)

func Rect(minX, minY, maxX, maxY float64) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{
		{X: minX, Y: minY},
		{X: maxX, Y: minY},
		{X: maxX, Y: maxY},
		{X: minX, Y: maxY},
	})
}

func Triangle(a, b, c geom.Vector2) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{a, b, c})
}

func Quad(a, b, c, d geom.Vector2) *geom.Polygon {
	return geom.NewPolygon([]geom.Vector2{a, b, c, d})
}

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

func Push(p *geom.Polygon, offset geom.Vector2) *geom.Polygon {
	return geom.TranslateBy(p, offset)
}
