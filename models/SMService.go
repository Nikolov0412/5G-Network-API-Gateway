// === File: models/sms.go ===
// This file contains the Go structs that map to the OpenAPI schemas
// for the Nnef_SMService. These structs are used for JSON
// marshalling and unmarshalling. The schemas are inferred from the
// OpenAPI specification as the referenced files are not available.
package models

// SmsData represents the JSON part of the SMS sending request.
type SmsData struct {
	// The OpenAPI spec refers to a schema from 'TS29577_Nipsmgw_SMService.yaml'.
	// This is a simplified model based on typical SMS data.
	DeliveryReportRequest bool   `json:"deliveryReportRequest"`
	MessageReference      string `json:"messageReference"`
	DestinationSmsfId     string `json:"destinationSmsfId,omitempty"`
}

// SmsDeliveryData represents the JSON part of the SMS delivery response.
type SmsDeliveryData struct {
	// The OpenAPI spec refers to a schema from 'TS29577_Nipsmgw_SMService.yaml'.
	// This is a simplified model based on typical delivery reports.
	DeliveryStatus string `json:"deliveryStatus"`
	Cause          string `json:"cause,omitempty"`
}
