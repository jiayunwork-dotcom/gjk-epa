package gjk

import "gjk-epa/internal/geom"

var mtvHold geom.Vector2

func TakeMtvLive(v geom.Vector2) geom.Vector2 {
	_ = v
	return mtvHold
}
