// === File: controllers/SMContextController.go ===
// This file contains the Gin handlers for the Nnef_SMContext API.
// It defines the controller struct and the functions that handle the
// create, release, update, and deliver operations.
package controllers

import (
	"log"
	"net/http"
	"time"

	"5g/mock"
	"5g/models"

	"github.com/gin-gonic/gin"
)

// SmContextController manages the SM Context API endpoints.
type SmContextController struct {
	Store *mock.SmContextStore
}

// RegisterSmContextRoutes sets up the API routes for the SM Context service.
func RegisterSmContextRoutes(r *gin.Engine, c *SmContextController) {
	// Group routes under the /nnef-smcontext/v1 path.
	smContextGroup := r.Group("/nnef-smcontext/v1")
	{
		smContextGroup.POST("/sm-contexts", c.CreateSmContext)

		smContextGroup.POST("/sm-contexts/:smContextId/release", c.ReleaseSmContext)

		smContextGroup.POST("/sm-contexts/:smContextId/update", c.UpdateSmContext)

		smContextGroup.POST("/sm-contexts/:smContextId/deliver", c.DeliverMoData)
	}
}

// === Handlers ===

// CreateSmContext handles the POST /sm-contexts request.
// @Summary Create a new SM Context
// @Description Creates a new SM Context, simulating the process of setting up a PDU Session.
// @Tags SM Context
// @Accept json
// @Produce json
// @Param smContextReq body models.SmContextCreateReqData true "SM Context Creation Request"
// @Success 201 {object} models.SmContext
// @Failure 400 {object} gin.H "Invalid request body"
// @Router /nnef-smcontext/v1/sm-contexts [post]
func (c *SmContextController) CreateSmContext(ctx *gin.Context) {
	var createData models.SmContextCreateReqData
	if err := ctx.ShouldBindJSON(&createData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	smContextId := "smc-" + mock.RandomString(10)
	newSmContext := models.SmContext{
		SmContextId:     smContextId,
		AmfId:           createData.AmfId,
		SmfId:           createData.SmfId,
		PduSessionId:    createData.PduSessionId,
		Dnn:             createData.Dnn,
		PduSessionType:  createData.PduSessionType,
		NotificationUri: createData.NotificationUri,
		CreatedAt:       time.Now().Format(time.RFC3339),
	}

	c.Store.Lock()
	c.Store.Data[smContextId] = newSmContext
	c.Store.Unlock()

	ctx.JSON(http.StatusCreated, newSmContext)
}

// ReleaseSmContext handles the POST /sm-contexts/{smContextId}/release request.
// @Summary Release an SM Context
// @Description Releases a previously created SM Context.
// @Tags SM Context
// @Accept json
// @Produce json
// @Param smContextId path string true "Identifier of the SM Context"
// @Param releaseReq body models.SmContextReleaseData true "SM Context Release Request"
// @Success 204 "No Content"
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 {object} gin.H "SM Context not found"
// @Router /nnef-smcontext/v1/sm-contexts/{smContextId}/release [post]
func (c *SmContextController) ReleaseSmContext(ctx *gin.Context) {
	smContextId := ctx.Param("smContextId")

	// Check if the SM Context exists.
	c.Store.RLock()
	_, exists := c.Store.Data[smContextId]
	c.Store.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "SM Context not found"})
		return
	}

	var releaseData models.SmContextReleaseData
	if err := ctx.ShouldBindJSON(&releaseData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Store.Lock()
	delete(c.Store.Data, smContextId)
	c.Store.Unlock()

	// In a real implementation, you would send a notification to the AF here.
	log.Printf("SM Context %s released due to cause: %s", smContextId, releaseData.Cause)

	ctx.Status(http.StatusNoContent)
}

// UpdateSmContext handles the POST /sm-contexts/{smContextId}/update request.
// @Summary Update an SM Context
// @Description Updates a previously created SM Context with new information.
// @Tags SM Context
// @Accept json
// @Produce json
// @Param smContextId path string true "Identifier of the SM Context"
// @Param updateReq body models.SmContextUpdateData true "SM Context Update Request"
// @Success 204 "No Content"
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 {object} gin.H "SM Context not found"
// @Router /nnef-smcontext/v1/sm-contexts/{smContextId}/update [post]
func (c *SmContextController) UpdateSmContext(ctx *gin.Context) {
	smContextId := ctx.Param("smContextId")

	// Check if the SM Context exists.
	c.Store.RLock()
	smContext, exists := c.Store.Data[smContextId]
	c.Store.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "SM Context not found"})
		return
	}

	var updateData models.SmContextUpdateData
	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update the SM Context with the new data.
	smContext.DlNiddEndPoint = updateData.DlNiddEndPoint
	smContext.NotificationUri = updateData.NotificationUri
	//smContext.SmContextConfig = updateData.SmContextConfig

	c.Store.Data[smContextId] = smContext

	ctx.Status(http.StatusNoContent)
}

// DeliverMoData handles the POST /sm-contexts/{smContextId}/deliver request.
// It is designed to handle multipart/related content as specified in the OpenAPI spec.
// For this mock, we'll primarily focus on parsing the JSON part.
// @Summary Deliver data to an SM Context
// @Description Delivers Mobile-Originated data to a specific SM Context.
// @Tags SM Context
// @Accept json
// @Produce json
// @Param smContextId path string true "Identifier of the SM Context"
// @Param deliverReq body models.DeliverReqData true "Deliver Request"
// @Success 200 {object} models.SmsDeliveryData
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 {object} gin.H "SM Context not found"
// @Router /nnef-smcontext/v1/sm-contexts/{smContextId}/deliver [post]
func (c *SmContextController) DeliverMoData(ctx *gin.Context) {
	smContextId := ctx.Param("smContextId")

	// Check if the SM Context exists.
	c.Store.Lock()
	_, exists := c.Store.Data[smContextId]
	c.Store.Unlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "SM Context not found"})
		return
	}

	// This is a simplified mock handler for multipart/related.
	// In a real implementation, you would need to parse the multipart form.
	var deliverData models.DeliverReqData
	if err := ctx.ShouldBindJSON(&deliverData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": "Expected application/json, but the OpenAPI spec is multipart/related. This is a mock simplified to a JSON body."})
		return
	}

	// Print the received data and simulate a successful delivery.
	log.Printf("Received Mobile-Originated data for SM Context %s: %+v", smContextId, deliverData)

	deliveryStatus := models.SmsDeliveryData{
		DeliveryStatus: "DELIVERED",
		Cause:          "SUCCESS",
	}

	ctx.JSON(http.StatusOK, deliveryStatus)
}
