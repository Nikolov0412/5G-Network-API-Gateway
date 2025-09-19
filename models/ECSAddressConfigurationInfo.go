package models

// EcsAddrCfgInfoSub represents an Individual ECS Address Configuration Information subscription data.
type EcsAddrCfgInfoSub struct {
	NotifUri          string                       `json:"notifUri"`
	NotifCorrId       string                       `json:"notifCorrId"`
	Dnns              []string                     `json:"dnns,omitempty"`
	Snssais           []Snssai                     `json:"snssais,omitempty"`
	InternalGroupId   string                       `json:"internalGroupId,omitempty"`
	ImmRepInd         bool                         `json:"immRepInd,omitempty"`
	ImmReports        []EcsAddrCfgInfoNotification `json:"immReports,omitempty"`
	SupportedFeatures string                       `json:"supportedFeatures,omitempty"`
	SubscriptionId    string                       `json:"subscriptionId,omitempty"`
}

// EcsAddrCfgInfoNotification represents notifications for ECS Address Configuration Information data.
type EcsAddrCfgInfoNotification struct {
	NotifCorrId    string   `json:"notifCorrId"`
	EcsAddrCfgInfo []string `json:"ecsAddrCfgInfo"`
}
