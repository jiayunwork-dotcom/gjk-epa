package samples

import (
	"strings"
	"testing"

	"gjk-epa/internal/geom"
)

func TestLoadClearanceRect(t *testing.T) {
	raw := `{
		"name": "clearance-rect",
		"body_a": { "label": "a", "vertices": [[-1,-1],[1,-1],[1,1],[-1,1]] },
		"body_b": { "label": "b", "vertices": [[3,-1],[5,-1],[5,1],[3,1]] }
	}`
	in, err := LoadBytes([]byte(raw))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if in.Name != "clearance-rect" {
		t.Fatalf("name = %q", in.Name)
	}
	if len(in.BodyA.Vertices) != 4 || len(in.BodyB.Vertices) != 4 {
		t.Fatalf("顶点数应为 4/4，实际 %d/%d", len(in.BodyA.Vertices), len(in.BodyB.Vertices))
	}
	a, b, err := in.Polygons()
	if err != nil {
		t.Fatalf("转多边形失败: %v", err)
	}
	if err := geom.ValidatePolygon(a, 0); err != nil {
		t.Fatalf("体 A 非法: %v", err)
	}
	if err := geom.ValidatePolygon(b, 0); err != nil {
		t.Fatalf("体 B 非法: %v", err)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"empty", "", "为空"},
		{"bad-json", `{`, "解析失败"},
		{"missing-a", `{"body_b":{"vertices":[[0,0],[1,0],[1,1]]}}`, "body_a"},
		{"missing-b", `{"body_a":{"vertices":[[0,0],[1,0],[1,1]]}}`, "body_b"},
	}
	for _, tc := range cases {
		_, err := LoadBytes([]byte(tc.raw))
		if err == nil {
			t.Fatalf("%s: 期望报错却没有", tc.name)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: 错误 %q 未包含 %q", tc.name, err.Error(), tc.want)
		}
	}
}

func TestBuiltinSamplesValid(t *testing.T) {
	for name, fn := range Builtin {
		a, b := fn()
		if err := geom.ValidatePolygon(a, 0); err != nil {
			t.Fatalf("内置 %s 体 A 非法: %v", name, err)
		}
		if err := geom.ValidatePolygon(b, 0); err != nil {
			t.Fatalf("内置 %s 体 B 非法: %v", name, err)
		}
	}
}

func TestOverlapRectsDepth(t *testing.T) {
	for _, d := range []float64{0.3, 0.7} {
		a, b := OverlapRects(d)
		left := 1 - d
		minX := b.Vertices[0].X
		for _, v := range b.Vertices {
			if v.X < minX {
				minX = v.X
			}
		}
		if minX != left {
			t.Fatalf("depth=%v: B 左边缘 x=%v, 期望 %v", d, minX, left)
		}
		if !geom.IsConvex(a, 0) || !geom.IsConvex(b, 0) {
			t.Fatalf("depth=%v: 重叠矩形应凸", d)
		}
	}
}

func TestNotchShapeIsConcave(t *testing.T) {
	shape := NotchShape()
	if geom.IsConvex(shape, 0) {
		t.Fatalf("凹槽形状不应被判定为凸")
	}
}

func TestConstructors(t *testing.T) {
	tri := Triangle(geom.Vector2{X: 0, Y: 0}, geom.Vector2{X: 2, Y: 0}, geom.Vector2{X: 0, Y: 2})
	if err := geom.ValidatePolygon(tri, 0); err != nil {
		t.Fatalf("三角形非法: %v", err)
	}
	quad := Quad(
		geom.Vector2{X: 0, Y: 0}, geom.Vector2{X: 2, Y: 0},
		geom.Vector2{X: 2, Y: 2}, geom.Vector2{X: 0, Y: 2},
	)
	if err := geom.ValidatePolygon(quad, 0); err != nil {
		t.Fatalf("四边形非法: %v", err)
	}
	for _, n := range []int{3, 5, 8} {
		reg := RegularPolygon(geom.Vector2{X: 1, Y: 1}, 2, n)
		if err := geom.ValidatePolygon(reg, 0); err != nil {
			t.Fatalf("正 %d 边形非法: %v", n, err)
		}
		if reg.Len() != n {
			t.Fatalf("正 %d 边形实际 %d 个顶点", n, reg.Len())
		}
	}
}
