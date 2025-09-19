package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// NnefController manages NNEF event exposure subscriptions.
type NnefController struct {
	Subs *mock.NnefSubscriptionStore
}

// RegisterNnefRoutes sets up the API endpoints for the Nnef_EventExposure service.
func RegisterNnefRoutes(r *gin.Engine) {
	c := &NnefController{Subs: mock.NewNnefSubscriptionStore()}
	mock.PreloadNnefSubscriptions(c.Subs)

	log.Println("Registering NNEF Event Exposure routes...")

	g := r.Group("/nnef-eventexposure/v1")
	{
		g.POST("/subscriptions", c.CreateIndividualSubcription)

		g.GET("/subscriptions/:subscriptionId", c.GetIndividualSubcription)

		g.PUT("/subscriptions/:subscriptionId", c.ReplaceIndividualSubcription)

		g.DELETE("/subscriptions/:subscriptionId", c.DeleteIndividualSubcription)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// CreateIndividualSubcription handles the POST request to create a new subscription.
// CreateEventExposure godoc
// @Summary Create an event exposure subscription
// @Description Creates a new event exposure subscription.
// @Tags Event Exposure
// @Accept json
// @Produce json
// @Param subscription body models.NefEventExposureSubsc true "Event Exposure Subscription"
// @Success 201 {object} models.NefEventExposureSubsc
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Router /nnef-eventexposure/v1/subscriptions [post]
func (c *NnefController) CreateIndividualSubcription(ctx *gin.Context) {
	var sub models.NefEventExposureSubsc
	if err := ctx.ShouldBindJSON(&sub); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := "sub-" + mock.RandomString(5)
	sub.SubscriptionId = id

	c.Subs.Lock()
	c.Subs.Data[id] = sub
	c.Subs.Unlock()

	ctx.Header("Location", "/nnef-eventexposure/v1/subscriptions/"+id)
	ctx.JSON(http.StatusCreated, sub)
}

// GetIndividualSubcription handles the GET request to retrieve a subscription.
// RetrieveEventExposure godoc
// @Summary Retrieve an event exposure subscription
// @Description Retrieves a specific event exposure subscription by its ID.
// @Tags Event Exposure
// @Produce json
// @Param subscriptionId path string true "Identifier of the event exposure subscription"
// @Success 200 {object} models.NefEventExposureSubsc
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-eventexposure/v1/subscriptions/{subscriptionId} [get]

func (c *NnefController) GetIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	sub, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	ctx.JSON(http.StatusOK, sub)
}

// ReplaceIndividualSubcription handles the PUT request to update a subscription.
// UpdateEventExposure godoc
// @Summary Replace/Update an event exposure subscription
// @Description Replaces or updates a specific event exposure subscription by its ID.
// @Tags Event Exposure
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the event exposure subscription"
// @Param subscription body models.NefEventExposureSubsc true "Updated Event Exposure Subscription"
// @Success 200 {object} models.NefEventExposureSubsc
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-eventexposure/v1/subscriptions/{subscriptionId} [put]

func (c *NnefController) ReplaceIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	_, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	var sub models.NefEventExposureSubsc
	if err := ctx.ShouldBindJSON(&sub); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sub.SubscriptionId = id
	c.Subs.Lock()
	c.Subs.Data[id] = sub
	c.Subs.Unlock()

	ctx.JSON(http.StatusOK, sub)
}

// DeleteIndividualSubcription handles the DELETE request to remove a subscription.
// DeleteEventExposure godoc
// @Summary Delete an event exposure subscription
// @Description Deletes a specific event exposure subscription by its ID.
// @Tags Event Exposure
// @Produce json
// @Param subscriptionId path string true "Identifier of the event exposure subscription"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-eventexposure/v1/subscriptions/{subscriptionId} [delete]

func (c *NnefController) DeleteIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.Lock()
	defer c.Subs.Unlock()

	if _, exists := c.Subs.Data[id]; !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	delete(c.Subs.Data, id)

	ctx.Status(http.StatusNoContent)
}
