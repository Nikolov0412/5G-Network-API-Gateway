package controllers

import (
	"5g/mock"
	"5g/models"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PfdController manages PFDs and their subscriptions.
type PfdController struct {
	PfdData       *mock.PfdDataStore
	Subscriptions *mock.PfdSubscriptionStore
}

// RegisterPfdRoutes sets up all the API endpoints for the PFD management service.
func RegisterPfdRoutes(r *gin.Engine) {
	c := &PfdController{
		PfdData:       mock.NewPfdDataStore(),
		Subscriptions: mock.NewPfdSubscriptionStore(),
	}
	mock.PreloadPfdData(c.PfdData)
	mock.PreloadPfdSubscriptions(c.Subscriptions)

	log.Println("Registering PFD management routes...")

	g := r.Group("/nnef-pfdmanagement/v1")
	{

		g.GET("/applications", c.Nnef_PFDmanagement_AllFetch)

		g.POST("/applications/partialpull", c.Nnef_PFDmanagement_AppFetchPartialUpdate)

		g.GET("/applications/:appId", c.Nnef_PFDmanagement_IndAppFetch)

		g.POST("/subscriptions", c.Nnef_PFDmanagement_CreateSubscr)

		g.PUT("/subscriptions/:subscriptionId", c.Nnef_PFDmanagement_ModifySubscr)

		g.DELETE("/subscriptions/:subscriptionId", c.Nnef_PFDmanagement_Unsubscribe)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// Nnef_PFDmanagement_AllFetch handles the GET /applications request.
// @Summary Fetch all PFDs or a list of PFDs for specific application identifiers
// @Description Retrieves a list of PFDs for all or specified application identifiers.
// @Tags PFD Management
// @Produce json
// @Param appId query string false "Application identifiers to filter by (comma-separated)"
// @Success 200 {array} models.PfdDataForApp
// @Failure 400 {object} gin.H "Invalid parameter format"
// @Router /nnef-pfdmanagement/v1/applications [get]
func (c *PfdController) Nnef_PFDmanagement_AllFetch(ctx *gin.Context) {
	appIdList := ctx.Query("appId")

	c.PfdData.RLock()
	defer c.PfdData.RUnlock()

	if appIdList != "" {
		appIds := strings.Split(appIdList, ",")
		var filteredData []models.PfdDataForApp
		for _, appId := range appIds {
			if data, ok := c.PfdData.Data[appId]; ok {
				filteredData = append(filteredData, data)
			}
		}
		ctx.JSON(http.StatusOK, filteredData)
		return
	}

	var allData []models.PfdDataForApp
	for _, data := range c.PfdData.Data {
		allData = append(allData, data)
	}
	ctx.JSON(http.StatusOK, allData)
}

// Nnef_PFDmanagement_AppFetchPartialUpdate handles the POST /applications/partialpull request.
// @Summary Partially retrieve and update PFDs
// @Description Allows for partial retrieval and update of PFDs based on a PFD update request.
// @Tags PFD Management
// @Accept json
// @Produce json
// @Param pfdUpdateReq body models.PfdUpdateReq true "PFD Update Request"
// @Success 200 {array} models.PfdDataForApp
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Router /nnef-pfdmanagement/v1/applications/partialpull [post]
func (c *PfdController) Nnef_PFDmanagement_AppFetchPartialUpdate(ctx *gin.Context) {
	var req models.PfdUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.PfdData.RLock()
	defer c.PfdData.RUnlock()

	var allData []models.PfdDataForApp
	for _, appId := range req.ExternalGroupIds {
		if data, ok := c.PfdData.Data[appId]; ok {
			allData = append(allData, data)
		}
	}

	ctx.JSON(http.StatusOK, allData)
}

// Nnef_PFDmanagement_IndAppFetch handles the GET /applications/{appId} request.

// @Summary Fetch PFDs for a specific application identifier
// @Description Retrieves PFDs for a single, specific application identifier.
// @Tags PFD Management
// @Produce json
// @Param appId path string true "Application identifier"
// @Success 200 {object} models.PfdDataForApp
// @Failure 404 {object} gin.H "Application PFDs not found"
// @Router /nnef-pfdmanagement/v1/applications/{appId} [get]
func (c *PfdController) Nnef_PFDmanagement_IndAppFetch(ctx *gin.Context) {
	appId := ctx.Param("appId")

	c.PfdData.RLock()
	data, exists := c.PfdData.Data[appId]
	c.PfdData.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Application PFDs not found"})
		return
	}

	ctx.JSON(http.StatusOK, data)
}

// Nnef_PFDmanagement_CreateSubscr handles the POST /subscriptions request.
// @Summary Create a PFD management subscription
// @Description Creates a new subscription for PFD management events.
// @Tags PFD Subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.PfdSubscription true "PFD Subscription"
// @Success 201 {object} models.PfdSubscription
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Router /nnef-pfdmanagement/v1/subscriptions [post]
func (c *PfdController) Nnef_PFDmanagement_CreateSubscr(ctx *gin.Context) {
	var sub models.PfdSubscription
	if err := ctx.ShouldBindJSON(&sub); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subID := uuid.New().String()
	sub.SubscriptionId = subID
	c.Subscriptions.Lock()
	c.Subscriptions.Data[subID] = sub
	c.Subscriptions.Unlock()

	ctx.Header("Location", fmt.Sprintf("/nnef-pfdmanagement/v1/subscriptions/%s", subID))
	ctx.JSON(http.StatusCreated, sub)
}

// Nnef_PFDmanagement_ModifySubscr handles the PUT request to update/replace an existing subscription.
// @Summary Modify a PFD management subscription
// @Description Modifies or replaces an existing PFD management subscription.
// @Tags PFD Subscriptions
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the PFD subscription"
// @Param subscription body models.PfdSubscription true "Updated PFD Subscription"
// @Success 200 {object} models.PfdSubscription
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-pfdmanagement/v1/subscriptions/{subscriptionId} [put]
func (c *PfdController) Nnef_PFDmanagement_ModifySubscr(ctx *gin.Context) {
	subID := ctx.Param("subscriptionId")

	var sub models.PfdSubscription
	if err := ctx.ShouldBindJSON(&sub); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Subscriptions.Lock()
	defer c.Subscriptions.Unlock()

	if _, ok := c.Subscriptions.Data[subID]; !ok {
		ctx.Status(http.StatusNotFound)
		return
	}

	sub.SubscriptionId = subID
	c.Subscriptions.Data[subID] = sub

	ctx.JSON(http.StatusOK, sub)
}

// Nnef_PFDmanagement_Unsubscribe handles the DELETE request to remove a subscription.
// @Summary Delete a PFD management subscription
// @Description Deletes an existing PFD management subscription.
// @Tags PFD Subscriptions
// @Produce json
// @Param subscriptionId path string true "Identifier of the PFD subscription"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-pfdmanagement/v1/subscriptions/{subscriptionId} [delete]
func (c *PfdController) Nnef_PFDmanagement_Unsubscribe(ctx *gin.Context) {
	subID := ctx.Param("subscriptionId")

	c.Subscriptions.Lock()
	defer c.Subscriptions.Unlock()

	if _, ok := c.Subscriptions.Data[subID]; !ok {
		ctx.Status(http.StatusNotFound)
		return
	}

	delete(c.Subscriptions.Data, subID)

	ctx.Status(http.StatusNoContent)
}
