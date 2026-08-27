package gjk

import "gjk-epa/internal/geom"

type SimplexPoint = geom.MinkowskiVertex

var origin = geom.Vector2{}

type Simplex struct {
	Points []SimplexPoint
}

func NewSimplex(p SimplexPoint) *Simplex {
	return &Simplex{Points: []SimplexPoint{p}}
}

func (s *Simplex) Len() int {
	return len(s.Points)
}

func (s *Simplex) Vertex(i int) SimplexPoint {
	return s.Points[i]
}

func (s *Simplex) Add(p SimplexPoint, eps float64) bool {
	for _, q := range s.Points {
		if q.W.Equal(p.W, eps) {
			return false
		}
	}
	s.Points = append(s.Points, p)
	return true
}

func (s *Simplex) Replace(subset []SimplexPoint) {
	s.Points = append(s.Points[:0], subset...)
}

func (s *Simplex) ClosestToOrigin() (closest SimplexPoint, subset []SimplexPoint) {
	switch len(s.Points) {
	case 1:
		return s.Points[0], []SimplexPoint{s.Points[0]}
	case 2:
		return closestOnSegmentToOrigin(s.Points[0], s.Points[1])
	case 3:
		return closestOnTriangleToOrigin(s.Points[0], s.Points[1], s.Points[2])
	default:
		return s.Points[0], []SimplexPoint{s.Points[0]}
	}
}

func closestOnSegmentToOrigin(p0, p1 SimplexPoint) (SimplexPoint, []SimplexPoint) {
	q, t := geom.ClosestOnSegment(origin, p0.W, p1.W)
	switch {
	case t <= 0:
		return p0, []SimplexPoint{p0}
	case t >= 1:
		return p1, []SimplexPoint{p1}
	}
	return SimplexPoint{
		W: q,
		A: p0.A.Add(p1.A.Sub(p0.A).Scale(t)),
		B: p0.B.Add(p1.B.Sub(p0.B).Scale(t)),
	}, []SimplexPoint{p0, p1}
}

func closestOnTriangleToOrigin(p0, p1, p2 SimplexPoint) (SimplexPoint, []SimplexPoint) {
	q, subset := geom.ClosestOnTriangle(origin, p0.W, p1.W, p2.W)

	pts := []SimplexPoint{p0, p1, p2}
	var idx []int
	for i, p := range pts {
		for _, sv := range subset {
			if p.W.Equal(sv, geom.DefaultEpsilon) {
				idx = append(idx, i)
				break
			}
		}
	}
	if len(idx) != len(subset) {
		return closestOnSegmentToOrigin(p0, p1)
	}

	var out SubsetWeight
	switch len(idx) {
	case 1:
		return pts[idx[0]], []SimplexPoint{pts[idx[0]]}
	case 2:
		i, j := idx[0], idx[1]
		t := paramAlong(pts[i].W, pts[j].W, q)
		if t <= 0 {
			return pts[i], []SimplexPoint{pts[i]}
		}
		if t >= 1 {
			return pts[j], []SimplexPoint{pts[j]}
		}
		return SimplexPoint{
			W: q,
			A: pts[i].A.Add(pts[j].A.Sub(pts[i].A).Scale(t)),
			B: pts[i].B.Add(pts[j].B.Sub(pts[i].B).Scale(t)),
		}, []SimplexPoint{pts[i], pts[j]}
	default:
		out = barycentric(pts[idx[0]].W, pts[idx[1]].W, pts[idx[2]].W, q)
		return SimplexPoint{
			W: q,
			A: pts[idx[0]].A.Scale(out.A).Add(pts[idx[1]].A.Scale(out.B)).Add(pts[idx[2]].A.Scale(out.C)),
			B: pts[idx[0]].B.Scale(out.A).Add(pts[idx[1]].B.Scale(out.B)).Add(pts[idx[2]].B.Scale(out.C)),
		}, []SimplexPoint{pts[idx[0]], pts[idx[1]], pts[idx[2]]}
	}
}

type SubsetWeight struct {
	A float64
	B float64
	C float64
}

func paramAlong(x, y, q geom.Vector2) float64 {
	l2 := y.Sub(x).NormSq()
	if l2 <= 0 {
		return 0
	}
	t := q.Sub(x).Dot(y.Sub(x)) / l2
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

func barycentric(a, b, c, q geom.Vector2) SubsetWeight {
	ab := b.Sub(a)
	ac := c.Sub(a)
	d := q.Sub(a)
	denom := ab.Cross(ac)
	if denom == 0 {
		return SubsetWeight{A: 1.0 / 3, B: 1.0 / 3, C: 1.0 / 3}
	}
	lambdaB := d.Cross(ac) / denom
	lambdaC := ab.Cross(d) / denom
	return SubsetWeight{
		A: 1 - lambdaB - lambdaC,
		B: lambdaB,
		C: lambdaC,
	}
}
