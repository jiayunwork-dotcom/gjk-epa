package gjk

import "gjk-epa/internal/geom"

type ContactInfo struct {
	Normal      geom.Vector2
	PointOnA    geom.Vector2
	PointOnB    geom.Vector2
	Magnitude   float64
	Penetrating bool
}

func (r Result) ToContact() ContactInfo {
	if r.IsPenetrating() {
		return ContactInfo{
			Normal:      r.Normal,
			PointOnA:    r.PenetrationOnA,
			PointOnB:    r.PenetrationOnB,
			Magnitude:   r.Depth,
			Penetrating: true,
		}
	}
	return ContactInfo{
		Normal:    r.Normal,
		PointOnA:  r.ClosestOnA,
		PointOnB:  r.ClosestOnB,
		Magnitude: r.Distance,
	}
}

func (c ContactInfo) PushBodyB() geom.Vector2 {
	if !c.Penetrating {
		return geom.Vector2{}
	}
	return c.Normal.Scale(c.Magnitude)
}

func (c ContactInfo) PushBodyA() geom.Vector2 {
	if !c.Penetrating {
		return geom.Vector2{}
	}
	return c.Normal.Scale(-c.Magnitude)
}

func (c ContactInfo) Gap() float64 {
	if c.Penetrating {
		return -c.Magnitude
	}
	return c.Magnitude
}
