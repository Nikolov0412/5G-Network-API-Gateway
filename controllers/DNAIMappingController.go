package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// DnaiMapController manages DNAI Mapping subscriptions.
type DnaiMapController struct {
	Subs *mock.DnaiMapSubscriptionStore
}

// RegisterDnaiMapRoutes sets up the API endpoints for the DNAI Mapping service.
func RegisterDnaiMapRoutes(r *gin.Engine) {
	c := &DnaiMapController{Subs: mock.NewDnaiMapSubscriptionStore()}
	mock.PreloadDnaiMapSubscriptions(c.Subs)

	log.Println("Registering DNAI Mapping routes...")

	g := r.Group("/nnef-dnai-mapping/v1")
	{

		g.POST("/subscriptions", c.CreateIndividualSubcription)

		g.GET("/subscriptions/:subscriptionId", c.GetIndividualSubcription)

		g.DELETE("/subscriptions/:subscriptionId", c.DeleteIndividualSubcription)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// CreateIndividualSubcription handles the POST request to create a new subscription.

// CreateDNAIMapping godoc
// @Summary Create a new DNAI Mapping subscription
// @Description Creates a new subscription for DNAI mapping events.
// @Tags DNAI Mapping
// @Accept json
// @Produce json
// @Param subData body models.DnaiMapSub true "DNAI Mapping Subscription Data"
// @Success 201 {object} models.DnaiMapSub
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Router /nnef-dnai-mapping/v1/subscriptions [post]
func (c *DnaiMapController) CreateIndividualSubcription(ctx *gin.Context) {
	var subData models.DnaiMapSub
	if err := ctx.ShouldBindJSON(&subData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := "dnai-sub-" + mock.RandomString(5)
	subData.SubscriptionId = id

	c.Subs.Lock()
	c.Subs.Data[id] = subData
	c.Subs.Unlock()

	ctx.Header("Location", "/nnef-dnai-mapping/v1/subscriptions/"+id)
	ctx.JSON(http.StatusCreated, subData)
}

// GetIndividualSubcription handles the GET request to retrieve a single subscription.

// RetrieveDNAIMapping godoc
// @Summary Retrieve a DNAI Mapping subscription
// @Description Retrieves an individual DNAI Mapping subscription by its ID.
// @Tags DNAI Mapping
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the subscription"
// @Success 200 {object} models.DnaiMapSub
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-dnai-mapping/v1/subscriptions/{subscriptionId} [get]

func (c *DnaiMapController) GetIndividualSubcription(ctx *gin.Context) {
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

// DeleteIndividualSubcription handles the DELETE request to remove a subscription.
// DeleteDNAIMapping godoc
// @Summary Delete a DNAI Mapping subscription
// @Description Deletes a specific DNAI Mapping subscription.
// @Tags DNAI Mapping
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the subscription"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-dnai-mapping/v1/subscriptions/{subscriptionId} [delete]
func (c *DnaiMapController) DeleteIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.Lock()
	defer c.Subs.Unlock()
	_, exists := c.Subs.Data[id]

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	delete(c.Subs.Data, id)
	ctx.Status(http.StatusNoContent)
}
