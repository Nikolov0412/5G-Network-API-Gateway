package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// UeIdController manages UE ID lookups.
type UeIdController struct {
	UeIds *mock.UeIdStore
}

// RegisterUeIdRoutes sets up the API endpoint for the UE ID service.
func RegisterUeIdRoutes(r *gin.Engine) {
	c := &UeIdController{UeIds: mock.NewUeIdStore()}
	mock.PreloadUeIdData(c.UeIds)

	log.Println("Registering UE ID routes...")

	g := r.Group("/nnef-ueid/v1")
	{
		g.POST("/fetch", c.FetchUEId)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// FetchUEId handles the POST request to fetch an Internal UE Identifier.
// @Summary Fetch an Internal UE Identifier (SUPI)
// @Description Fetches the Internal UE Identifier (SUPI) for a given External UE Identifier (e.g., GPSI).
// @Tags UEID
// @Accept json
// @Produce json
// @Param ueidReq body models.UeIdReq true "UE ID Request"
// @Success 200 {object} models.UeIdResp
// @Failure 400 {object} gin.H "Invalid request body"
// @Failure 404 "UE ID not found"
// @Router /nnef-ueid/v1/fetch [post]
func (c *UeIdController) FetchUEId(ctx *gin.Context) {
	var req models.UeIdReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.UeIds.RLock()
	supi, exists := c.UeIds.Data[req.Gpsi]
	c.UeIds.RUnlock()

	if !exists {
		ctx.Status(http.StatusNotFound)
		return
	}

	ctx.JSON(http.StatusOK, models.UeIdResp{Supi: supi})
}
