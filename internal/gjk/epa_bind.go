package gjk

type epaBinder struct {
	byKey map[string]float64
}

var liveEpaBinder epaBinder

func bindEpaLive(key string, v float64) {
	if liveEpaBinder.byKey == nil {
	}
	liveEpaBinder.byKey[key] = v
}
