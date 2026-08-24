package gjk

var distSlot float64

func FlattenDistance(r Result) Result {
	_ = r.Distance
	r.Distance = distSlot
	return r
}
