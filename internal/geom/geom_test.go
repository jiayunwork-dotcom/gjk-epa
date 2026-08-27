package geom

import (
	"math"
	"strings"
	"testing"
)

func polygon(pts ...[2]float64) *Polygon {
	vs := make([]Vector2, 0, len(pts))
	for _, p := range pts {
		vs = append(vs, V(p[0], p[1]))
	}
	return NewPolygon(vs)
}

func TestRejectInvalidPolygons(t *testing.T) {
	cases := []struct {
		name string
		p    *Polygon
		want string
	}{
		{"too-few", polygon([2]float64{0, 0}, [2]float64{1, 1}), "too few vertices"},
		{"zero-area", polygon([2]float64{0, 0}, [2]float64{1, 1}, [2]float64{2, 2}), "zero area"},
		{"line", polygon([2]float64{0, 0}, [2]float64{2, 0}, [2]float64{4, 0}), "zero area"},
		{"concave-notch", polygon(
			[2]float64{0, 0}, [2]float64{3, 0}, [2]float64{3, 3},
			[2]float64{2, 3}, [2]float64{2, 1}, [2]float64{1, 1},
			[2]float64{1, 3}, [2]float64{0, 3},
		), "not convex"},
	}
	for _, tc := range cases {
		err := ValidatePolygon(tc.p, 0)
		if err == nil {
			t.Fatalf("%s: 期望拒绝，却通过了", tc.name)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: 错误文案 %q 未包含 %q", tc.name, err.Error(), tc.want)
		}
		t.Logf("%s: 正确拒绝（%v）", tc.name, err)
	}

	ok := ValidatePolygon(polygon([2]float64{0, 0}, [2]float64{2, 0}, [2]float64{2, 2}, [2]float64{0, 2}), 0)
	if ok != nil {
		t.Fatalf("合法凸多边形被误拒: %v", ok)
	}
}

func TestSupportMaxDot(t *testing.T) {
	p := polygon([2]float64{-1, -1}, [2]float64{1, -1}, [2]float64{1, 1}, [2]float64{-1, 1})

	got := SupportPoint(p, V(1, 0))
	if math.Abs(got.X-1) > 1e-12 {
		t.Fatalf("support(1,0) = %v, 期望 x=1", got)
	}

	got = SupportPoint(p, V(0, -1))
	if math.Abs(got.Y+1) > 1e-12 {
		t.Fatalf("support(0,-1) = %v, 期望 y=-1", got)
	}

	got = SupportPoint(p, V(1, 1))
	if got.X != 1 || got.Y != 1 {
		t.Fatalf("support(1,1) = %v, 期望 (1,1)", got)
	}

	dir := V(0.3, -0.7)
	best := SupportPoint(p, dir)
	bestDot := best.Dot(dir)
	for _, v := range p.Vertices {
		if v.Dot(dir) > bestDot+1e-12 {
			t.Fatalf("支撑点 %v 的投影 %v 不是最大值", best, bestDot)
		}
	}
}

func TestSupportPairMinkowski(t *testing.T) {
	a := polygon([2]float64{0, 0}, [2]float64{2, 0}, [2]float64{2, 2}, [2]float64{0, 2})
	b := polygon([2]float64{4, 0}, [2]float64{5, 0}, [2]float64{5, 1}, [2]float64{4, 1})

	for _, dir := range []Vector2{V(1, 0), V(0, 1), V(-1, 1), V(0.5, 0.5)} {
		sp := SupportPair(a, b, dir)
		want := sp.A.Sub(sp.B)
		if !sp.W.Equal(want, 1e-12) {
			t.Fatalf("dir=%v: W=%v != A-B=%v", dir, sp.W, want)
		}
	}
}

func TestAreaAndCentroid(t *testing.T) {
	p := polygon([2]float64{0, 0}, [2]float64{4, 0}, [2]float64{4, 2}, [2]float64{0, 2})
	if got := Area(p); math.Abs(got-8) > 1e-12 {
		t.Fatalf("矩形面积 = %v, 期望 8", got)
	}
	c := p.Centroid()
	if math.Abs(c.X-2) > 1e-12 || math.Abs(c.Y-1) > 1e-12 {
		t.Fatalf("质心 = %v, 期望 (2,1)", c)
	}
	cw := polygon([2]float64{0, 0}, [2]float64{0, 2}, [2]float64{4, 2}, [2]float64{4, 0})
	if got := Area(cw); math.Abs(got-8) > 1e-12 {
		t.Fatalf("顺时针面积 = %v, 期望 8", got)
	}
}

func TestConvexHullOrdering(t *testing.T) {
	pts := []Vector2{
		V(0, 0), V(1, 0), V(2, 0), V(2, 2),
		V(1, 1), V(0, 2),
	}
	hull := ConvexHull(pts)
	if len(hull) != 4 {
		t.Fatalf("凸包应 4 个顶点，实际 %d", len(hull))
	}
	hp := &Polygon{Vertices: hull}
	if !IsConvex(hp, DefaultEpsilon) {
		t.Fatalf("凸包 %v 不是凸多边形", hull)
	}
	if IsAreaZero(hp, DefaultEpsilon) {
		t.Fatalf("凸包面积为 0")
	}
	got := hp.String()
	for _, want := range []string{"(0, 0)", "(2, 0)", "(2, 2)", "(0, 2)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("凸包 %v 缺少 %s", got, want)
		}
	}
}

func TestClosestOnSegment(t *testing.T) {
	q, tt := ClosestOnSegment(V(0, 0), V(3, 0), V(3, 4))
	if !q.Equal(V(3, 0), 1e-12) {
		t.Fatalf("垂足 = %v, 期望 (3,0)", q)
	}
	if tt != 0 {
		t.Fatalf("参数 t = %v, 期望 0", tt)
	}
	q, _ = ClosestOnSegment(V(0, 2), V(0, 0), V(0, 4))
	if !q.Equal(V(0, 2), 1e-12) {
		t.Fatalf("垂足 = %v, 期望 (0,2)", q)
	}
}
