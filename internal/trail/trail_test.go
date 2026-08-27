package trail

import (
	"os"
	"path/filepath"
	"testing"

	"gjk-epa/internal/gjk"
	"gjk-epa/internal/samples"
)

func TestWriteReadRoundTrip(t *testing.T) {
	in, err := samples.LoadFile("../../example/clearance-rect.json")
	if err != nil {
		in = &samples.Input{
			Name:  "clearance-rect",
			BodyA: samples.BodySpec{Vertices: [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}},
			BodyB: samples.BodySpec{Vertices: [][2]float64{{3, -1}, {5, -1}, {5, 1}, {3, 1}}},
		}
	}
	a, b, err := in.Polygons()
	if err != nil {
		t.Fatal(err)
	}
	res, err := gjk.SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rec := FromResult(in.Name, res)
	dir := t.TempDir()
	path := filepath.Join(dir, "gap.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matches(rec, 1e-9) {
		t.Fatalf("round-trip mismatch: %+v vs %+v", got, rec)
	}
	if got.Distance < 1.9 || got.Distance > 2.1 {
		t.Fatalf("distance %v", got.Distance)
	}
}

func TestEmptyFileRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestTruncatedJSONRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestWALReplayAfterTruncatedTail(t *testing.T) {
	a, b := samples.ClearanceRect()
	r1, err := gjk.SolvePair(a, b)
	if err != nil {
		t.Fatal(err)
	}
	pa, pb := samples.OverlapRects(0.3)
	r2, err := gjk.SolvePair(pa, pb)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "gap.wal")
	if err := AppendWAL(path, FromResult("sep", r1)); err != nil {
		t.Fatal(err)
	}
	if err := AppendWAL(path, FromResult("pen", r2)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cut := len(raw) - 10
	if cut < 1 {
		t.Fatal("wal too small")
	}
	if err := TruncateWALTail(path, cut); err != nil {
		t.Fatal(err)
	}
	last, err := LastCommitted(path)
	if err != nil {
		t.Fatal(err)
	}
	want := FromResult("sep", r1)
	if !last.Matches(want, 1e-9) {
		t.Fatalf("truncated tail polluted prefix: %+v vs %+v", last, want)
	}
}
