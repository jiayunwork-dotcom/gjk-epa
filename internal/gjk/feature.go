package gjk

import "gjk-epa/internal/geom"

type FeatureKind int

const (
	FeatureUnknown FeatureKind = iota
	FeatureVertexVertex
	FeatureVertexEdge
	FeatureEdgeEdge
)

func (k FeatureKind) String() string {
	switch k {
	case FeatureVertexVertex:
		return "vertex-vertex"
	case FeatureVertexEdge:
		return "vertex-edge"
	case FeatureEdgeEdge:
		return "edge-edge"
	default:
		return "unknown"
	}
}

func ClassifyFeature(p *geom.Polygon, pt geom.Vector2, eps float64) (onVertex, onEdge bool) {
	if p == nil || p.Len() == 0 {
		return false, false
	}
	for _, v := range p.Vertices {
		if v.Equal(pt, eps) {
			return true, false
		}
	}
	n := p.Len()
	for i := 0; i < n; i++ {
		a := p.Vertices[i]
		b := p.Vertices[(i+1)%n]
		q, _ := geom.ClosestOnSegment(pt, a, b)
		if q.Equal(pt, eps) {
			return false, true
		}
	}
	return false, false
}

func (r Result) Feature(a, b *geom.Polygon, eps float64) FeatureKind {
	ptA := r.ClosestOnA
	ptB := r.ClosestOnB
	if r.IsPenetrating() {
		ptA = r.PenetrationOnA
		ptB = r.PenetrationOnB
	}
	va, ea := ClassifyFeature(a, ptA, eps)
	vb, eb := ClassifyFeature(b, ptB, eps)
	switch {
	case va && vb:
		return FeatureVertexVertex
	case ea && eb:
		return FeatureEdgeEdge
	case (va && eb) || (ea && vb):
		return FeatureVertexEdge
	default:
		return FeatureUnknown
	}
}
