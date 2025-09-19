package models

// DnaiMapSub represents a DNAI Mapping subscription.
type DnaiMapSub struct {
	NotifUri      string `json:"notifUri"`
	NotifCorrId   string `json:"notifCorrId"`
	Suci          string `json:"suci,omitempty"`
	Dnai          string `json:"dnai,omitempty"`
	SubscriptionId string `json:"subscriptionId,omitempty"`
}

// DnaiMapUpdateNotif represents a DNAI Mapping update notification.
type DnaiMapUpdateNotif struct {
	NotifCorrId string   `json:"notifCorrId"`
	DnaiMaps    []DnaiMap `json:"dnaiMaps"`
}

// DnaiMap represents a single DNAI Mapping entry.
type DnaiMap struct {
	Suci string `json:"suci"`
	Dnai string `json:"dnai"`
}
