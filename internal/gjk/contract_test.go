package gjk

import (
	"testing"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/samples"
)

func TestWitnessAgreesWithSupport(t *testing.T) {
	a, b := samples.ClearanceRect()
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !r.WitnessAgrees(1e-6) {
		t.Fatalf("witness delta %v vs n*d %v", r.WitnessDelta(), r.Normal.Scale(r.Distance))
	}
	if !r.SupportAgreesWithDistance(1e-6) {
		t.Fatalf("support %v vs distance %v", r.Support.Norm(), r.Distance)
	}
}

func TestSwapBodiesFlipsNormal(t *testing.T) {
	a, b := samples.ClearanceRect()
	fwd, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := SwapBodies(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !NormalFlipsOnSwap(fwd, rev, 1e-6) {
		t.Fatalf("swap did not flip normal: fwd=%v rev=%v", fwd.Normal, rev.Normal)
	}
	pa, pb := samples.OverlapRects(0.4)
	pf, err := SolvePair(pa, pb)
	if err != nil {
		t.Fatal(err)
	}
	pr, err := SwapBodies(pa, pb)
	if err != nil {
		t.Fatal(err)
	}
	if !NormalFlipsOnSwap(pf, pr, 1e-5) {
		t.Fatalf("penetrating swap did not flip: fwd d=%v n=%v rev d=%v n=%v", pf.Depth, pf.Normal, pr.Depth, pr.Normal)
	}
}

func TestTOIMatchesSeparatedDistance(t *testing.T) {
	a, b := samples.ClearanceRect()
	r0, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	speed := 0.5
	vel := r0.Normal.Scale(-speed)
	toi, err := TimeOfImpact(a, b, vel)
	if err != nil {
		t.Fatal(err)
	}
	want := r0.Distance / speed
	if absf(toi.Time-want) > 1e-6 {
		t.Fatalf("TOI %v want %v", toi.Time, want)
	}
	if !toi.Hit {
		t.Fatal("expected hit at first contact")
	}
}

func TestEPAPushThenGJKTouches(t *testing.T) {
	a, b := samples.OverlapRects(0.35)
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsPenetrating() {
		t.Fatal("expected penetrating")
	}
	after, err := PushThenQuery(a, b, r)
	if err != nil {
		t.Fatal(err)
	}
	if after.IsPenetrating() && after.Depth > 1e-5 {
		t.Fatalf("after MTV still penetrating depth=%v", after.Depth)
	}
	if after.IsSeparated() && after.Distance > 1e-4 {
		t.Fatalf("after MTV still gapped distance=%v", after.Distance)
	}
}

func TestFeatureOnClearanceRectIsVertexOrEdge(t *testing.T) {
	a, b := samples.ClearanceRect()
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	k := r.Feature(a, b, 1e-6)
	if k == FeatureUnknown {
		t.Fatalf("contact point not on either polygon feature: %s", k)
	}
	va, ea := ClassifyFeature(a, r.ClosestOnA, 1e-6)
	if !va && !ea {
		t.Fatalf("ClosestOnA %v not on body A", r.ClosestOnA)
	}
	vb, eb := ClassifyFeature(b, r.ClosestOnB, 1e-6)
	if !vb && !eb {
		t.Fatalf("ClosestOnB %v not on body B", r.ClosestOnB)
	}
}

func TestHullDistanceAgreesWithGJK(t *testing.T) {
	a, b := samples.ClearanceRect()
	r, err := SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := geom.MinkowskiOriginDistance(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if absf(d-r.Distance) > 1e-5 {
		t.Fatalf("hull origin distance %v vs GJK %v", d, r.Distance)
	}
	pa, pb := samples.OverlapRects(0.25)
	inside, err := geom.ContainsOrigin(pa, pb)
	if err != nil {
		t.Fatal(err)
	}
	if !inside {
		t.Fatal("overlapping pair must contain origin in A⊖B")
	}
}
