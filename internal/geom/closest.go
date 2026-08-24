package geom

// ClosestOnSegment 返回线段 (a,b) 上距离点 p 最近的点及参数 t∈[0,1]。
func ClosestOnSegment(p, a, b Vector2) (Vector2, float64) {
	ab := b.Sub(a)
	l2 := ab.NormSq()
	if l2 <= 0 {
		return a, 0
	}
	t := p.Sub(a).Dot(ab) / l2
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return a.Add(ab.Scale(t)), t
}

// SegmentSegmentDistance 返回两线段之间的最近距离。
func SegmentSegmentDistance(a1, a2, b1, b2 Vector2) float64 {
	// 对每条线段取端点试探，再求两线段所在直线的最近点并夹逼。
	d1, _ := ClosestOnSegment(a1, b1, b2)
	d2, _ := ClosestOnSegment(a2, b1, b2)
	d3, _ := ClosestOnSegment(b1, a1, a2)
	d4, _ := ClosestOnSegment(b2, a1, a2)
	best := a1.DistanceSq(d1)
	for _, d := range []struct {
		pt Vector2
		o  Vector2
	}{
		{a2, d2}, {b1, d3}, {b2, d4},
	} {
		if sq := ptDistSq(d.pt, d.o); sq < best {
			best = sq
		}
	}
	return mathSqrt(best)
}

func ptDistSq(p, o Vector2) float64 {
	return p.DistanceSq(o)
}

// ClosestOnTriangle 返回三角形 (a,b,c) 上距离点 p 最近的点，
// 以及决定该点的顶点子集（1、2 或 3 个顶点，按重心凸组合）。
//
// 采用区域重心判定（Ericson, Real-Time Collision Detection 的
// closestPtPointTriangle 思路），对退化三角形回退到最近边。
func ClosestOnTriangle(p, a, b, c Vector2) (Vector2, []Vector2) {
	ab := b.Sub(a)
	ac := c.Sub(a)
	ap := p.Sub(a)

	d1 := ab.Dot(ap)
	d2 := ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return a, []Vector2{a}
	}

	bp := p.Sub(b)
	d3 := ab.Dot(bp)
	d4 := ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return b, []Vector2{b}
	}

	vc := d1*d4 - d3*d2
	if vc <= 0 && d1 >= 0 && d3 <= 0 {
		t := d1 / (d1 - d3)
		return a.Add(ab.Scale(t)), []Vector2{a, b}
	}

	cp := p.Sub(c)
	d5 := ab.Dot(cp)
	d6 := ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return c, []Vector2{c}
	}

	vb := d5*d2 - d1*d6
	if vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return a.Add(ac.Scale(w)), []Vector2{a, c}
	}

	va := d3*d6 - d5*d4
	if va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return b.Add(c.Sub(b).Scale(w)), []Vector2{b, c}
	}

	denom := 1 / (va + vb + vc)
	v := vb * denom
	w := vc * denom
	q := a.Add(ab.Scale(v)).Add(ac.Scale(w))
	return q, []Vector2{a, b, c}
}
