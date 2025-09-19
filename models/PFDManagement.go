package models

import "time"

// PfdContent represents the content of a PFD for an application identifier.
type PfdContent struct {
	PfdID            string   `json:"pfdId"`
	FlowDescriptions []string `json:"flowDescriptions,omitempty"`
	Urls             []string `json:"urls,omitempty"`
	DomainNames      []string `json:"domainNames,omitempty"`
	DnProtocol       string   `json:"dnProtocol,omitempty"`
	SourceNfType     string   `json:"sourceNfType,omitempty"`
}

// PfdDataForApp represents the PFDs for an application identifier.
type PfdDataForApp struct {
	ApplicationID     string       `json:"applicationId"`
	Pfds              []PfdContent `json:"pfds,omitempty"`
	CachingTime       time.Time    `json:"cachingTime,omitempty"`
	CachingTimer      int          `json:"cachingTimer,omitempty"`
	PfdTimestamp      time.Time    `json:"pfdTimestamp,omitempty"`
	PartialFlag       bool         `json:"partialFlag,omitempty"`
	SupportedFeatures string       `json:"supportedFeatures,omitempty"`
}

// PfdSubscription represents a PFD subscription.
type PfdSubscription struct {
	ApplicationIds    []string `json:"applicationIds,omitempty"`
	NotifyUri         string   `json:"notifyUri"`
	SupportedFeatures string   `json:"supportedFeatures"`
	SubscriptionId    string   `json:"-"`
}

// PfdChangeNotification represents information related to a notification of PFD change.
type PfdChangeNotification struct {
	ApplicationID string       `json:"applicationId"`
	RemovalFlag   bool         `json:"removalFlag,omitempty"`
	PartialFlag   bool         `json:"partialFlag,omitempty"`
	Pfds          []PfdContent `json:"pfds,omitempty"`
}

// NotificationPush represents the information to be used by the NF service consumer.
type NotificationPush struct {
	AppIds       []string `json:"appIds"`
	AllowedDelay int      `json:"allowedDelay,omitempty"`
	PfdOp        string   `json:"pfdOp,omitempty"`
}

// PfdChangeReport represents an error report on PFD change.
type PfdChangeReport struct {
	PfdError      ProblemDetails `json:"pfdError"`
	ApplicationID []string       `json:"applicationId"`
}

// ApplicationForPfdRequest contains the application identifier(s) for the PFD(s) request.
type ApplicationForPfdRequest struct {
	ApplicationID string    `json:"applicationId"`
	PfdTimestamp  time.Time `json:"pfdTimestamp"`
}

// PfdOperation indicates the operation to be applied on PFD(s).
// This is a placeholder for the enum from the spec.
type PfdOperation string

const (
	PfdOperationRetrieve    PfdOperation = "RETRIEVE"
	PfdOperationFullPull    PfdOperation = "FULLPULL"
	PfdOperationPartialPull PfdOperation = "PARTIALPULL"
	PfdOperationRemove      PfdOperation = "REMOVE"
)

// NOTE: ProblemDetails and other common types from TS29571 are not defined here to avoid redundancy.
// They are assumed to be in your common models package.
// For this mock, we will use a simplified ProblemDetails struct.
type ProblemDetails struct {
	Title  string `json:"title,omitempty"`
	Status int    `json:"status,omitempty"`
	Detail string `json:"detail,omitempty"`
}
type PfdUpdateReq struct {
	ExternalId       string          `json:"externalId,omitempty"`
	ExternalGroupIds []string        `json:"externalGroupIds,omitempty"`
	NotificationUri  string          `json:"notificationUri,omitempty"`
	PfdDatas         []PfdDataForApp `json:"pfdDatas"`
}
