package models

// EasDeploySubData represents an Individual EAS Deployment Event Subscription resource.
type EasDeploySubData struct {
	AppId          string                 `json:"appId,omitempty"`
	DnnSnssaiInfos []DnnSnssaiInformation `json:"dnnSnssaiInfos,omitempty"`
	EventId        EasEvent               `json:"eventId"`
	EventsNotifs   []EasDeployInfoData    `json:"eventsNotifs,omitempty"`
	ImmRep         bool                   `json:"immRep,omitempty"`
	InterGroupId   string                 `json:"interGroupId,omitempty"`
	NotifId        string                 `json:"notifId"`
	NotifUri       string                 `json:"notifUri"`
	SubscriptionId string                 `json:"subscriptionId,omitempty"`
}

// EasDeployInfoNotif represents notifications on EAS Deployment Information changes.
type EasDeployInfoNotif struct {
	EasDepNotifs []EasDepNotification `json:"easDepNotifs"`
	NotifId      string               `json:"notifId"`
}

// EasDepNotification represents an EAS Deployment Notification.
type EasDepNotification struct {
	EasDepInfo EasDeployInfoData `json:"easDepInfo"`
	EventId    EasEvent          `json:"eventId"`
}

// EasDeployInfoData represents the EAS Deployment Information to be reported.
type EasDeployInfoData struct {
	AppId           string                     `json:"appId,omitempty"`
	DnaiInfos       map[string]DnaiInformation `json:"dnaiInfos,omitempty"`
	Dnn             string                     `json:"dnn,omitempty"`
	FqdnPatternList []FqdnPatternMatchingRule  `json:"fqdnPatternList"`
	InternalGroupId string                     `json:"internalGroupId,omitempty"`
	Snssai          Snssai                     `json:"snssai,omitempty"`
	TargetAfId      string                     `json:"targetAfId,omitempty"`
}

// EasEvent represents the EAS event enumeration.
type EasEvent string

const (
	EasInfoChg EasEvent = "EAS_INFO_CHG"
)

// The following are simplified, mock-only models to make the example runnable.
type DnnSnssaiInformation struct {
	Dnn    string `json:"dnn"`
	Snssai Snssai `json:"snssai"`
}

type DnaiInformation struct {
	// Simplified for this example.
	EasIpAddress []string `json:"easIpAddress,omitempty"`
}

type FqdnPatternMatchingRule struct {
	Pattern string `json:"pattern"`
}
