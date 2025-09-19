package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"5g/mock" // Use the correct import path for your project
	"5g/models"
)

// EcsAddrController manages NEF ECS Address subscriptions.
type EcsAddrController struct {
	Subs *mock.EcsAddrSubscriptionStore
}

// RegisterEcsAddrRoutes sets up the API endpoints for the NEF ECS Address service.
func RegisterEcsAddrRoutes(r *gin.Engine) {
	c := &EcsAddrController{Subs: mock.NewEcsAddrSubscriptionStore()}
	mock.PreloadEcsAddrSubscriptions(c.Subs)

	log.Println("Registering NEF ECS Address routes...")

	g := r.Group("/nnef-ecs-addr-cfg-info/v1")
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
func (c *EcsAddrController) CreateIndividualSubcription(ctx *gin.Context) {
	var subData models.EcsAddrCfgInfoSub
	if err := ctx.ShouldBindJSON(&subData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := "ecs-sub-" + mock.RandomString(5)
	subData.SubscriptionId = id

	c.Subs.Lock()
	c.Subs.Data[id] = subData
	c.Subs.Unlock()

	ctx.Header("Location", "/nnef-ecs-addr-cfg-info/v1/subscriptions/"+id)
	ctx.JSON(http.StatusCreated, subData)
}

// GetIndividualSubcription handles the GET request to retrieve a single subscription.
func (c *EcsAddrController) GetIndividualSubcription(ctx *gin.Context) {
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
func (c *EcsAddrController) ReplaceIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	_, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found."})
		return
	}

	var subData models.EcsAddrCfgInfoSub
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
func (c *EcsAddrController) DeleteIndividualSubcription(ctx *gin.Context) {
	id := ctx.Param("subscriptionId")

	c.Subs.RLock()
	_, exists := c.Subs.Data[id]
	c.Subs.RUnlock()

	if !exists {
		ctx.Status(http.StatusNoContent)
		return
	}

	c.Subs.Lock()
	delete(c.Subs.Data, id)
	c.Subs.Unlock()

	ctx.Status(http.StatusNoContent)
}
