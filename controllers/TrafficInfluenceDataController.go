package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// TrafficInfluController manages NNEF Traffic Influence subscriptions.
type TrafficInfluController struct {
	Subs *mock.TrafficInfluSubscriptionStore
}

// RegisterTrafficInfluRoutes sets up the API endpoints for the Nnef_TrafficInfluenceData service.
func RegisterTrafficInfluRoutes(r *gin.Engine) {
	c := &TrafficInfluController{Subs: mock.NewTrafficInfluSubscriptionStore()}
	mock.PreloadTrafficInfluSubscriptions(c.Subs)

	log.Println("Registering NNEF Traffic Influence Data routes...")

	g := r.Group("/nnef-traffic-influence-data/v1")
	{
		g.POST("/subscriptions", c.CreateIndividualSubcription)

		g.GET("/subscriptions", c.ReadAllSubscriptions)

		g.GET("/subscriptions/:subscriptionId", c.GetIndividualSubcription)

		g.PUT("/subscriptions/:subscriptionId", c.ReplaceIndividualSubcription)

		g.DELETE("/subscriptions/:subscriptionId", c.DeleteIndividualSubcription)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// CreateIndividualSubcription handles the POST request to create a new subscription.
// @Summary Create a new traffic influence subscription
// @Description Creates a new subscription to monitor and report on traffic influence data.
// @Tags Traffic Influence Subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.TrafficInfluDataSub true "Traffic Influence Subscription"
// @Success 201 {object} models.TrafficInfluDataSub
// @Failure 400 {object} gin.H "Invalid request body"
// @Router /nnef-traffic-influence-data/v1/subscriptions [post]
func (c *TrafficInfluController) CreateIndividualSubcription(ctx *gin.Context) {
	var subData models.TrafficInfluDataSub
	if err := ctx.ShouldBindJSON(&subData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subData.SubscriptionId = mock.RandomString(10)

	c.Subs.Lock()
	c.Subs.Data[subData.SubscriptionId] = subData
	c.Subs.Unlock()

	ctx.Header("Location", "/nnef-traffic-influence-data/v1/subscriptions/"+subData.SubscriptionId)
	ctx.JSON(http.StatusCreated, subData)
}

// ReadAllSubscriptions handles the GET /subscriptions request.
// @Summary Read all traffic influence subscriptions
// @Description Retrieves a list of all existing traffic influence subscriptions.
// @Tags Traffic Influence Subscriptions
// @Produce json
// @Success 200 {array} models.TrafficInfluDataSub
// @Router /nnef-traffic-influence-data/v1/subscriptions [get]
func (c *TrafficInfluController) ReadAllSubscriptions(ctx *gin.Context) {
	c.Subs.RLock()
	defer c.Subs.RUnlock()

	var subscriptions []models.TrafficInfluDataSub
	for _, sub := range c.Subs.Data {
		subscriptions = append(subscriptions, sub)
	}

	ctx.JSON(http.StatusOK, subscriptions)
}

// GetIndividualSubcription handles the GET request to retrieve a single subscription.
// @Summary Read an individual traffic influence subscription
// @Description Retrieves the details of a specific traffic influence subscription by its ID.
// @Tags Traffic Influence Subscriptions
// @Produce json
// @Param subscriptionId path string true "Identifier of the traffic influence subscription"
// @Success 200 {object} models.TrafficInfluDataSub
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-traffic-influence-data/v1/subscriptions/{subscriptionId} [get]
func (c *TrafficInfluController) GetIndividualSubcription(ctx *gin.Context) {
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
// @Summary Replace an individual traffic influence subscription
// @Description Replaces an existing traffic influence subscription with new data.
// @Tags Traffic Influence Subscriptions
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the traffic influence subscription"
// @Param subscription body models.TrafficInfluDataSub true "Updated Traffic Influence Subscription"
// @Success 200 {object} models.TrafficInfluDataSub
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-traffic-influence-data/v1/subscriptions/{subscriptionId} [put]
func (c *TrafficInfluController) ReplaceIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	_, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	var subData models.TrafficInfluDataSub
	if err := ctx.ShouldBindJSON(&subData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	subData.SubscriptionId = id

	c.Subs.Lock()
	c.Subs.Data[id] = subData
	c.Subs.Unlock()

	ctx.JSON(http.StatusOK, subData)
}

// DeleteIndividualSubcription handles the DELETE request to remove a subscription.
// @Summary Delete a traffic influence subscription
// @Description Deletes a specific traffic influence subscription by its ID.
// @Tags Traffic Influence Subscriptions
// @Produce json
// @Param subscriptionId path string true "Identifier of the traffic influence subscription"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-traffic-influence-data/v1/subscriptions/{subscriptionId} [delete]
func (c *TrafficInfluController) DeleteIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	_, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	c.Subs.Lock()
	delete(c.Subs.Data, id)
	c.Subs.Unlock()

	ctx.Status(http.StatusNoContent)
}
