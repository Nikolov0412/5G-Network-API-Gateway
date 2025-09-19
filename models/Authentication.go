package models

// UAVAuthInfo represents the UAV authentication data.
type UAVAuthInfo struct {
	Gpsi                string          `json:"gpsi,omitempty"`
	ServiceLevelId      string          `json:"serviceLevelId"`
	AuthNotificationURI string          `json:"authNotificationURI,omitempty"`
	IpAddr              string          `json:"ipAddr,omitempty"`
	Pei                 string          `json:"pei,omitempty"`
	AuthServerAddress   string          `json:"authServerAddress,omitempty"`
	AuthMsg             string          `json:"authMsg,omitempty"`
	AuthContainer       []AuthContainer `json:"authContainer,omitempty"`
	UeLocInfo           UserLocation    `json:"ueLocInfo,omitempty"`
	Dnn                 string          `json:"dnn,omitempty"`
	SNssai              ExtSnssai       `json:"sNssai,omitempty"`
	NfType              string          `json:"nfType"`
}

// UAVAuthResponse represents the UAV authentication response data.
type UAVAuthResponse struct {
	Gpsi           string          `json:"gpsi"`
	ServiceLevelId string          `json:"serviceLevelId,omitempty"`
	AuthMsg        string          `json:"authMsg,omitempty"`
	AuthContainer  []AuthContainer `json:"authContainer,omitempty"`
	AuthResult     AuthResult      `json:"authResult,omitempty"`
	NotifyCorrId   string          `json:"notifyCorrId,omitempty"`
}

// UAVAuthFailure represents the UAV authentication failure data.
type UAVAuthFailure struct {
	Error              ProblemDetails `json:"error"`
	UasResourceRelease bool           `json:"uasResourceRelease,omitempty"`
}

// AuthNotification represents a UAV-related notification.
type AuthNotification struct {
	Gpsi           string          `json:"gpsi"`
	ServiceLevelId string          `json:"serviceLevelId"`
	NotifyCorrId   string          `json:"notifyCorrId"`
	AuthMsg        string          `json:"authMsg,omitempty"`
	AuthContainer  []AuthContainer `json:"authContainer,omitempty"`
	NotifType      string          `json:"notifType"`
}

// AuthContainer represents authentication/authorization data.
type AuthContainer struct {
	AuthMsgType    string     `json:"authMsgType,omitempty"`
	AuthMsgPayload string     `json:"authMsgPayload,omitempty"`
	AuthResult     AuthResult `json:"authResult,omitempty"`
}

// AuthResult represents the result of authentication.
type AuthResult string

const (
	AuthSuccess AuthResult = "AUTH_SUCCESS"
	AuthFail    AuthResult = "AUTH_FAIL"
)

// UserLocation represents the user's location.
type UserLocation struct {
	// Simplified for mock purposes.
	Eutraicellid string `json:"eutraicellid,omitempty"`
}

// ExtSnssai represents the S-NSSAI.
type ExtSnssai struct {
	Sst int    `json:"sst,omitempty"`
	Sd  string `json:"sd,omitempty"`
}

// The following are simplified, mock-only models to make the example runnable.
type Gpsi struct{}
type Pei struct{}
type Dnn string
type Uri string
type IpAddr string
type Bytes string
