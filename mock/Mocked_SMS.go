// === File: mock/sms_mock.go ===
// This file provides simple functions for generating mock data for
// the Nnef_SMService.
package mock

import (
	"5g/models"
)

// MockSmsData generates a sample SmsData struct for testing.
func MockSmsData(ref string) models.SmsData {
	return models.SmsData{
		DeliveryReportRequest: true,
		MessageReference:      ref,
		DestinationSmsfId:     "smsf-mock-id",
	}
}

// MockSmsDeliveryData generates a sample SmsDeliveryData struct for testing.
func MockSmsDeliveryData() models.SmsDeliveryData {
	return models.SmsDeliveryData{
		DeliveryStatus: "DELIVERED",
		Cause:          "SUCCESS",
	}
}
