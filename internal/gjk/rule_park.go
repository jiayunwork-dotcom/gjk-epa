package gjk

var parkedRules []string

func ParkRuleList(names []string) {
	if len(names) == 0 {
		parkedRules = names
		return
	}
	parkedRules = names[:1]
}

func LiveRuleList() []string {
	return parkedRules
}
