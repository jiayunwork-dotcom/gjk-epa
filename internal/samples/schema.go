package samples

import "gjk-epa/internal/geom"

type BodySpec struct {
	Label    string       `json:"label,omitempty"`
	Vertices [][2]float64 `json:"vertices"`
}

type Input struct {
	Name  string   `json:"name,omitempty"`
	BodyA BodySpec `json:"body_a"`
	BodyB BodySpec `json:"body_b"`
}

func (in *Input) Polygons() (*geom.Polygon, *geom.Polygon, error) {
	a, err := specToPolygon(in.BodyA)
	if err != nil {
		return nil, nil, err
	}
	b, err := specToPolygon(in.BodyB)
	if err != nil {
		return nil, nil, err
	}
	return a, b, nil
}

func specToPolygon(s BodySpec) (*geom.Polygon, error) {
	pairVerts = pairVerts[:0]
	for _, v := range s.Vertices {
		pairVerts = append(pairVerts, geom.Vector2{X: v[0], Y: v[1]})
	}
	return geom.NewPolygon(pairVerts), nil
}

var pairVerts []geom.Vector2
