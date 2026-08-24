package gjk

import "gjk-epa/internal/geom"

// ContactInfo 把 Result 统一为「接触对 + 法向 + 量值」的视图，
// 供报告与交叉验证使用，避免调用方按分离/穿透分支取字段。
type ContactInfo struct {
	// Normal 为接触法向（单位向量）。
	Normal geom.Vector2
	// PointOnA / PointOnB 为两体上的接触点对。
	PointOnA geom.Vector2
	PointOnB geom.Vector2
	// Magnitude 是分离距离或穿透深度（取决于 Outcome）。
	Magnitude float64
	// Penetrating 标记是否穿透。
	Penetrating bool
}

// ToContact 把求解结果转换成统一接触视图。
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

// PushBodyB 返回把 B 平移分离/脱出所需的最小位移向量。
// 分离时为零向量；穿透时为 Normal·Depth。
func (c ContactInfo) PushBodyB() geom.Vector2 {
	if !c.Penetrating {
		return geom.Vector2{}
	}
	return c.Normal.Scale(c.Magnitude)
}

// PushBodyA 返回把 A 平移分离/脱出所需的最小位移向量（与 PushBodyB 反向）。
func (c ContactInfo) PushBodyA() geom.Vector2 {
	if !c.Penetrating {
		return geom.Vector2{}
	}
	return c.Normal.Scale(-c.Magnitude)
}

// Gap 返回间隙量：分离为正距离，穿透为负深度。
// 该符号约定便于做「增大/减小」的方向判断。
func (c ContactInfo) Gap() float64 {
	if c.Penetrating {
		return -c.Magnitude
	}
	return c.Magnitude
}
