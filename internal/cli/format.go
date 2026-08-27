package cli

import (
	"fmt"

	"gjk-epa/internal/gjk"
)

func FormatResult(r gjk.Result) string {
	out := fmt.Sprintf("contact: %s\n", r.Outcome)
	if r.IsSeparated() {
		out += fmt.Sprintf("distance: %.6f\n", r.Distance)
		out += fmt.Sprintf("normal: %.6f %.6f\n", r.Normal.X, r.Normal.Y)
		out += fmt.Sprintf("closest on A: %.6f %.6f\n", r.ClosestOnA.X, r.ClosestOnA.Y)
		out += fmt.Sprintf("closest on B: %.6f %.6f\n", r.ClosestOnB.X, r.ClosestOnB.Y)
		out += fmt.Sprintf("support: %.6f %.6f\n", r.Support.X, r.Support.Y)
		out += fmt.Sprintf("iterations: %d\n", r.Iterations)
	} else if r.IsPenetrating() {
		out += fmt.Sprintf("depth: %.6f\n", r.Depth)
		out += fmt.Sprintf("push normal: %.6f %.6f\n", r.Normal.X, r.Normal.Y)
		out += fmt.Sprintf("penetration on A: %.6f %.6f\n", r.PenetrationOnA.X, r.PenetrationOnA.Y)
		out += fmt.Sprintf("penetration on B: %.6f %.6f\n", r.PenetrationOnB.X, r.PenetrationOnB.Y)
		out += fmt.Sprintf("gjk iterations: %d\n", r.Iterations)
		out += fmt.Sprintf("epa iterations: %d\n", r.EPAIterations)
	}
	return out
}

func FormatContact(c gjk.ContactInfo) string {
	gap := c.Gap()
	if c.Penetrating {
		return fmt.Sprintf("penetrating depth=%.6f push=(%.6f, %.6f) gap=%+.6f",
			c.Magnitude, c.Normal.X, c.Normal.Y, gap)
	}
	return fmt.Sprintf("separated distance=%.6f normal=(%.6f, %.6f) gap=%+.6f",
		c.Magnitude, c.Normal.X, c.Normal.Y, gap)
}

func FormatMTV(c gjk.ContactInfo) string {
	mtv := c.PushBodyB()
	if mtv.IsZero(1e-12) {
		return "mtv: none (separated)"
	}
	return fmt.Sprintf("mtv: %.6f %.6f", mtv.X, mtv.Y)
}
