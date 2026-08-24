package samples

import "gjk-epa/internal/geom"

// BodySpec 描述输入文件中的单个零件轮廓。
type BodySpec struct {
	// Label 是可选的零件名，仅用于报告显示。
	Label string `json:"label,omitempty"`
	// Vertices 是逆时针排列的凸多边形顶点。
	Vertices [][2]float64 `json:"vertices"`
}

// Input 是 `gjk-epa query <file>` 接受的输入文档结构。
//
// 示例：
//
//	{
//	  "name": "clearance-rect",
//	  "body_a": { "label": "a", "vertices": [[-1,-1],[1,-1],[1,1],[-1,1]] },
//	  "body_b": { "label": "b", "vertices": [[3,-1],[5,-1],[5,1],[3,1]] }
//	}
type Input struct {
	// Name 是算例名，可选。
	Name string `json:"name,omitempty"`
	// BodyA 是第一个零件轮廓。
	BodyA BodySpec `json:"body_a"`
	// BodyB 是第二个零件轮廓。
	BodyB BodySpec `json:"body_b"`
}

// Polygons 把输入解析为两个凸多边形。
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

// specToPolygon 把顶点数组转成 geom.Polygon。
func specToPolygon(s BodySpec) (*geom.Polygon, error) {
	verts := make([]geom.Vector2, 0, len(s.Vertices))
	for _, v := range s.Vertices {
		verts = append(verts, geom.Vector2{X: v[0], Y: v[1]})
	}
	return geom.NewPolygon(verts), nil
}
