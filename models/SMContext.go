// === File: models/smcontext.go ===
// This file contains the Go structs that map to the OpenAPI schemas
// for the Nnef_SMContext service. These structs are used for JSON
// marshalling and unmarshalling.
package models

// SmContext represents the main SM Context resource.
type SmContext struct {
	SmContextId     string `json:"smContextId"`
	AmfId           string `json:"amfId"`
	SmfId           string `json:"smfId"`
	PduSessionId    int32  `json:"pduSessionId"`
	Dnn             string `json:"dnn"`
	PduSessionType  string `json:"pduSessionType"`
	NotificationUri string `json:"notificationUri"`
	// Additional fields for mock data
	DlNiddEndPoint  string `json:"dlNiddEndPoint,omitempty"`
	SmContextConfig string `json:"smContextConfig,omitempty"`
	CreatedAt       string `json:"createdAt"`
}

type SmContextCreateReqData struct {
	AmfId           string `json:"amfId"`
	SmfId           string `json:"smfId"`
	PduSessionId    int32  `json:"pduSessionId"`
	Dnn             string `json:"dnn"`
	PduSessionType  string `json:"pduSessionType"`
	NotificationUri string `json:"notificationUri"`
}

// SmContextCreateData represents the body of the SM Context creation request.
type SmContextCreateData struct {
	Supi              string                 `json:"supi"`
	PduSessionId      int32                  `json:"pduSessionId"`
	Dnn               string                 `json:"dnn"`
	Snssai            Snssai                 `json:"snssai"`
	NefId             string                 `json:"nefId"`
	DlNiddEndPoint    string                 `json:"dlNiddEndPoint"`
	NotificationUri   string                 `json:"notificationUri"`
	NiddInfo          NiddInformation        `json:"niddInfo"`
	RdsSupport        bool                   `json:"rdsSupport"`
	SmContextConfig   SmContextConfiguration `json:"smContextConfig"`
	SupportedFeatures string                 `json:"supportedFeatures"`
}

// SmContextCreatedData represents the body of the successful creation response.
type SmContextCreatedData struct {
	Supi              string `json:"supi"`
	PduSessionId      int32  `json:"pduSessionId"`
	Dnn               string `json:"dnn"`
	Snssai            Snssai `json:"snssai"`
	NefId             string `json:"nefId"`
	RdsSupport        bool   `json:"rdsSupport"`
	ExtBufSupport     bool   `json:"extBufSupport"`
	SupportedFeatures string `json:"supportedFeatures"`
	MaxPacketSize     int32  `json:"maxPacketSize,omitempty"`
}

// SmContextReleaseData represents the body of the SM Context release request.
type SmContextReleaseData struct {
	Cause ReleaseCause `json:"cause"`
}

// SmContextReleasedData represents the body of the successful release response.
type SmContextReleasedData struct {
	SmallDataRateStatus SmallDataRateStatus `json:"smallDataRateStatus"`
	ApnRateStatus       ApnRateStatus       `json:"apnRateStatus"`
}

// SmContextUpdateData represents the body of the SM Context update request.
type SmContextUpdateData struct {
	DlNiddEndPoint  string                 `json:"dlNiddEndPoint"`
	NotificationUri string                 `json:"notificationUri"`
	SmContextConfig SmContextConfiguration `json:"smContextConfig"`
}

// DeliverReqData represents the JSON part of the multipart/related request
// for the deliver service.
type DeliverReqData struct {
	Data RefToBinaryData `json:"data"`
}

// NiddInformation provides information related to NIDD.
type NiddInformation struct {
	ExtGroupId string `json:"extGroupId,omitempty"`
	Gpsi       string `json:"gpsi,omitempty"`
	AfId       string `json:"afId,omitempty"`
}

// SmContextConfiguration contains NIDD configuration for the SM Context.
type SmContextConfiguration struct {
	SmalDataRateControl *SmallDataRateControl `json:"smalDataRateControl,omitempty"`
	SmallDataRateStatus *SmallDataRateStatus  `json:"smallDataRateStatus,omitempty"`
	ServPlmnDataRateCtl *int32                `json:"servPlmnDataRateCtl,omitempty"`
}

// SmallDataRateControl defines the configuration for small data rate control.
type SmallDataRateControl struct {
	TimeUnit                  SmallDataRateControlTimeUnit `json:"timeUnit"`
	MaxPacketRateUl           int32                        `json:"maxPacketRateUl"`
	MaxPacketRateDl           int32                        `json:"maxPacketRateDl"`
	MaxAdditionalPacketRateUl int32                        `json:"maxAdditionalPacketRateUl,omitempty"`
	MaxAdditionalPacketRateDl int32                        `json:"maxAdditionalPacketRateDl,omitempty"`
}

// === Common Data Types from TS29571 and others ===

// Snssai from TS29571
type Snssai struct {
	Sst int32  `json:"sst"`
	Sd  string `json:"sd,omitempty"`
}

// ApnRateStatus from TS29571
type ApnRateStatus struct {
	RemainingAllowedPdu int32 `json:"remainingAllowedPdu"`
	ValidityTime        int32 `json:"validityTime"`
}

// SmallDataRateStatus from TS29571
type SmallDataRateStatus struct {
	RemainPacketsUl int32 `json:"remainPacketsUl"`
	RemainPacketsDl int32 `json:"remainPacketsDl"`
	ValidityTime    int32 `json:"validityTime"`
}

// RefToBinaryData from TS29571
type RefToBinaryData struct {
	ContentId string `json:"contentId"`
}

// Enumeration types
type ReleaseCause string

const (
	PduSessionReleased ReleaseCause = "PDU_SESSION_RELEASED"
)

type SmallDataRateControlTimeUnit string

const (
	Minute     SmallDataRateControlTimeUnit = "MINUTE"
	Hour       SmallDataRateControlTimeUnit = "HOUR"
	Day        SmallDataRateControlTimeUnit = "DAY"
	Week       SmallDataRateControlTimeUnit = "WEEK"
	SixMinutes SmallDataRateControlTimeUnit = "6MINUTES"
)
