package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// NnefEasController manages NNEF EAS deployment subscriptions.
type NnefEasController struct {
	Subs *mock.EasSubscriptionStore
}

// RegisterNnefEasRoutes sets up the API endpoints for the Nnef_EASDeployment service.
func RegisterNnefEasRoutes(r *gin.Engine) {
	c := &NnefEasController{Subs: mock.NewEasSubscriptionStore()}
	mock.PreloadEasSubscriptions(c.Subs)

	log.Println("Registering NNEF EAS Deployment routes...")

	g := r.Group("/nnef-eas-deployment/v1")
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

// CreateEASDeploy godoc
// @Summary Create a new EAS Deployment subscription
// @Description Creates a new subscription for EAS deployment events.
// @Tags EAS Deployment
// @Accept json
// @Produce json
// @Param subData body models.EasDeploySubData true "EAS Deployment Subscription Data"
// @Success 201 {object} models.EasDeploySubData
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Router /nnef-eas-deployment/v1/subscriptions [post]
func (c *NnefEasController) CreateIndividualSubcription(ctx *gin.Context) {
	var subData models.EasDeploySubData
	if err := ctx.ShouldBindJSON(&subData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := "eas-sub-" + mock.RandomString(5)
	subData.SubscriptionId = id

	c.Subs.Lock()
	c.Subs.Data[id] = subData
	c.Subs.Unlock()

	ctx.Header("Location", "/nnef-eas-deployment/v1/subscriptions/"+id)
	ctx.JSON(http.StatusCreated, subData)
}

// GetIndividualSubcription handles the GET request to retrieve a subscription.

// RetrieveEASDeploy godoc
// @Summary Retrieve an EAS Deployment subscription
// @Description Retrieves an individual EAS Deployment subscription by its ID.
// @Tags EAS Deployment
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the subscription"
// @Success 200 {object} models.EasDeploySubData
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-eas-deployment/v1/subscriptions/{subscriptionId} [get]
func (c *NnefEasController) GetIndividualSubcription(ctx *gin.Context) {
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

// DeleteEASDeploy godoc
// @Summary Delete an EAS Deployment subscription
// @Description Deletes a specific EAS Deployment subscription.
// @Tags EAS Deployment
// @Accept json
// @Produce json
// @Param subscriptionId path string true "Identifier of the subscription"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Subscription not found"
// @Router /nnef-eas-deployment/v1/subscriptions/{subscriptionId} [delete]
func (c *NnefEasController) DeleteIndividualSubcription(ctx *gin.Context) {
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
