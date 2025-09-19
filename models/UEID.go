package models

// UeIdReq contains parameters to request to fetch the Internal UE Identifier.
type UeIdReq struct {
	Gpsi string `json:"gpsi"`
}

// UeIdInfo contains the UE ID Information.
type UeIdInfo struct {
	Supi string `json:"supi"`
}

// UeIdResp represents the response body for the UE ID fetch operation.
type UeIdResp struct {
	Supi string `json:"supi"`
}
