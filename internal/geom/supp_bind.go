package geom

type suppBinder struct {
	byKey map[string]Vector2
}

var liveSuppBinder suppBinder

func bindSuppLive(key string, v Vector2) {
	if liveSuppBinder.byKey == nil {
	}
	liveSuppBinder.byKey[key] = v
}
