package gjk

import (
	"errors"
	"math"
	"testing"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/samples"
)

func approxEq(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6
}

func TestClearanceRectDistance(t *testing.T) {
	a, b := samples.ClearanceRect()
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatalf("求解失败: %v", err)
	}
	if !r.IsSeparated() {
		t.Fatalf("期望分离，实际 %v", r.Outcome)
	}
	if !approxEq(r.Distance, 2.0) {
		t.Fatalf("距离 = %.9f, 期望 2.0", r.Distance)
	}
	if !approxEq(r.Normal.X, 1.0) || !approxEq(r.Normal.Y, 0.0) {
		t.Fatalf("法向 = %v, 期望 (1,0)", r.Normal)
	}
	if !approxEq(r.ClosestOnA.X, 1.0) {
		t.Fatalf("A 上最近点 x = %v, 期望 1", r.ClosestOnA.X)
	}
	if !approxEq(r.ClosestOnB.X, 3.0) {
		t.Fatalf("B 上最近点 x = %v, 期望 3", r.ClosestOnB.X)
	}
	if !approxEq(r.Support.Norm(), r.Distance) {
		t.Fatalf("支撑点模长 %v 不等于距离 %v", r.Support.Norm(), r.Distance)
	}
}

func TestGlobalTranslateInvariance(t *testing.T) {
	a, b := samples.ClearanceRect()
	r0, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}

	offset := geom.Vector2{X: 7.25, Y: -3.5}
	r1, err := SolvePair(geom.TranslateBy(a, offset), geom.TranslateBy(b, offset))
	if err != nil {
		t.Fatal(err)
	}
	if !approxEq(r1.Distance, r0.Distance) {
		t.Fatalf("整体平移后距离 %.9f != 原距离 %.9f", r1.Distance, r0.Distance)
	}
	pa, pb := samples.OverlapRects(0.5)
	p0, err := SolvePair(pa, pb)
	if err != nil {
		t.Fatal(err)
	}
	p1, err := SolvePair(geom.TranslateBy(pa, offset), geom.TranslateBy(pb, offset))
	if err != nil {
		t.Fatal(err)
	}
	if !approxEq(p1.Depth, p0.Depth) {
		t.Fatalf("穿透深度整体平移后 %.9f != 原深度 %.9f", p1.Depth, p0.Depth)
	}
}

func TestSeparationTranslateIncreasesDistance(t *testing.T) {
	a, b := samples.ClearanceRect()
	r0, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}

	for _, d := range []float64{0.1, 0.3, 0.7} {
		moved := geom.TranslateBy(b, r0.Normal.Scale(d))
		r1, err := SolvePair(a, moved)
		if err != nil {
			t.Fatalf("d=%v: %v", d, err)
		}
		if !r1.IsSeparated() {
			t.Fatalf("d=%v: 平移后不应穿透", d)
		}
		delta := r1.Distance - r0.Distance
		if !approxEq(delta, d) {
			t.Fatalf("d=%v: 距离增量 %.9f, 期望 %.9f", d, delta, d)
		}
	}
}

func TestPenetrationDepthMatchesOverlap(t *testing.T) {
	for _, depth := range []float64{0.1, 0.2, 0.5, 0.8, 1.4} {
		a, b := samples.OverlapRects(depth)
		r, err := SolvePair(a, b)
		if err != nil {
			t.Fatalf("depth=%v: %v", depth, err)
		}
		if r.IsSeparated() {
			t.Fatalf("depth=%v: 重叠却被报成分离（距离 %v），EPA 深度缺失", depth, r.Distance)
		}
		if !r.IsPenetrating() {
			t.Fatalf("depth=%v: 期望 penetrating", depth)
		}
		if !approxEq(r.Depth, depth) {
			t.Fatalf("depth=%v: EPA 深度 %.9f, 期望 %.9f", depth, r.Depth, depth)
		}
		shifted := geom.TranslateBy(b, r.Normal.Scale(r.Depth))
		rs, err := SolvePair(a, shifted)
		if err != nil {
			t.Fatalf("depth=%v: 平移后求解失败: %v", depth, err)
		}
		if rs.IsPenetrating() && rs.Depth > 1e-6 {
			t.Fatalf("depth=%v: 沿推开方向平移后仍穿透 %.6f，推开方向不可信", depth, rs.Depth)
		}
	}
}

func TestPenetrationReportsPenetrating(t *testing.T) {
	a, b := samples.OverlapRects(0.5)
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Outcome != OutcomePenetrating {
		t.Fatalf("期望 penetrating，实际 %v", r.Outcome)
	}
	if r.Depth <= 0 {
		t.Fatalf("穿透深度应为正，实际 %v", r.Depth)
	}
	if r.Normal.Norm() < 0.999 || r.Normal.Norm() > 1.001 {
		t.Fatalf("法向应为单位向量，实际模长 %v", r.Normal.Norm())
	}
	if r.EPAIterations <= 0 {
		t.Fatalf("EPA 迭代数应 > 0，实际 %d", r.EPAIterations)
	}
}

func TestIterationLimitError(t *testing.T) {
	a, b := samples.ClearanceRect()
	s := NewSolver(a, b)
	s.Options = NewOptions().WithMaxIterations(1)
	_, err := s.Solve()
	if err == nil {
		t.Fatalf("迭代上限 1 应超限报错，却没有错误")
	}
	var il *ErrIterationLimit
	if !errors.As(err, &il) {
		t.Fatalf("期望 ErrIterationLimit，实际 %T: %v", err, err)
	}
	t.Logf("超限错误: %v", err)
}

func TestSupportOnMinkowskiBoundary(t *testing.T) {
	a, b := samples.SeparatedTriangles()
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsSeparated() {
		t.Fatalf("期望分离")
	}
	if !approxEq(r.Support.Norm(), r.Distance) {
		t.Fatalf("支撑点模长 %v 应等于距离 %v", r.Support.Norm(), r.Distance)
	}
	diff := geom.MinkowskiDifference(a, b)
	hull := geom.ConvexHull(diff)
	found := false
	for _, v := range hull {
		if v.Equal(r.Support, 1e-9) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("支撑点 %v 不在闵可夫斯基差凸包顶点集中", r.Support)
	}
}

func TestRotationPreservesGeometry(t *testing.T) {
	a, b := samples.ClearanceRect()
	r0, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	tr := geom.RotateAbout(geom.Vector2{}, math.Pi/4)
	ra := tr.ApplyPolygon(a)
	rb := tr.ApplyPolygon(b)
	r1, err := SolvePair(ra, rb)
	if err != nil {
		t.Fatal(err)
	}
	if !approxEq(r1.Distance, r0.Distance) {
		t.Fatalf("整体旋转后距离 %.9f != 原距离 %.9f", r1.Distance, r0.Distance)
	}
}
