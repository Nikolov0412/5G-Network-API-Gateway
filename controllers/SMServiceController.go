// === File: controllers/SMSController.go ===
// This file contains the Gin handler for the Nnef_SMService API.
// It defines the controller struct and the functions that handle the
// Send SMS operation.
package controllers

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SMSController manages the SMS API endpoints.
type SMSController struct {
	// This controller doesn't require an in-memory store for this operation,
	// as it's a request-response pattern rather than a CRUD operation.
}

// RegisterSMSRoutes sets up the API routes for the SMS service.
func RegisterSMSRoutes(r *gin.Engine) {
	c := &SMSController{}

	// Group routes under the /nnef-smservice/v1 path.
	smsGroup := r.Group("/nnef-smservice/v1")
	{
		smsGroup.POST("/sm-contexts/:supi/sendsms", c.SendSMS)
	}
}

// === Handlers ===

// SendSMS handles the POST /sm-contexts/{supi}/sendsms request.
// @Summary Send SMS payload
// @Description Sends an SMS payload for a given UE. The request body is multipart/related.
// @Tags SMS Service
// @Accept multipart/related
// @Produce json
// @Param supi path string true "Identifier of the UE (SUPI)"
// @Param request body object true "SMS Payload"
// @Success 200 {object} models.SmsDeliveryData
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 415 {object} gin.H "Unsupported Media Type"
// @Router /nnef-smservice/v1/sm-contexts/{supi}/sendsms [post]
func (c *SMSController) SendSMS(ctx *gin.Context) {
	supi := ctx.Param("supi")

	// The OpenAPI spec defines a multipart/related request body.
	// Gin's default binding doesn't directly support this complex type.
	// In a real implementation, you would need to parse the multipart
	// form manually. For this mock, we will simply log the received data
	// and return a mock response.

	// Check the Content-Type header.
	contentType := ctx.ContentType()
	if !strings.HasPrefix(contentType, "multipart/related") {
		ctx.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Unsupported Media Type", "details": "Expected multipart/related"})
		return
	}

	// --- Simplified Mock Implementation ---
	// We're skipping the actual multipart parsing and assuming we
	// successfully received the request.
	log.Printf("Received SendSMS request for SUPI: %s", supi)

	// For the multipart/related response, we'll construct it manually.
	// This is a simplified example that sends a JSON response. A real
	// implementation would need to build a proper multipart body with
	// the `application/vnd.3gpp.sms` binary part.
	ctx.Writer.Header().Set("Content-Type", "multipart/related; type=\"application/json\"; boundary=go-multipartsms")
	ctx.Writer.Write([]byte("--go-multipartsms\r\n"))
	ctx.Writer.Write([]byte("Content-Type: application/json\r\n"))
	ctx.Writer.Write([]byte("Content-ID: <jsondata>\r\n\r\n"))

	// Create a JSON payload for the delivery report.
	jsonPayload := `{"deliveryStatus": "DELIVERED", "cause": "SUCCESS"}`
	ctx.Writer.Write([]byte(jsonPayload))
	ctx.Writer.Write([]byte("\r\n--go-multipartsms--\r\n"))
}
