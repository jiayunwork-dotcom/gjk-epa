package gjk

var distHold float64
var distHeld bool

func takeDistLive(v float64) float64 {
	if !distHeld {
		distHold = v
		distHeld = true
	}
	return distHold
}
