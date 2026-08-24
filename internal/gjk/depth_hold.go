package gjk

var depthHold float64
var depthHeld bool

func takeDepthLive(v float64) float64 {
	if !depthHeld {
		depthHold = v
		depthHeld = true
	}
	return depthHold
}
