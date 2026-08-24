package gjk

var contactHold ContactInfo
var contactHeld bool

func TakeContactLive(c ContactInfo) ContactInfo {
	if !contactHeld {
		contactHold = c
		contactHeld = true
	}
	return contactHold
}
