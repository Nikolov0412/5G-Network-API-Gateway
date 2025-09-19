package controllers

import (
	"log"
	"net/http"

	"5g/mock" // Use the correct import path for your project
	"5g/models"

	"github.com/gin-gonic/gin"
)

// NnefAuthController manages NNEF authentication for UAVs.
type NnefAuthController struct {
	AuthStore *mock.UavAuthStore
}

// RegisterNnefAuthRoutes sets up the API endpoints for the Nnef_Authentication service.
func RegisterNnefAuthRoutes(r *gin.Engine) {
	c := &NnefAuthController{AuthStore: mock.NewUavAuthStore()}
	mock.PreloadUavAuth(c.AuthStore)

	log.Println("Registering NNEF Authentication routes...")

	g := r.Group("/nnef-authentication/v1")
	{

		g.POST("/uav-authentications", c.UAVAuthentication)
	}
}

// ====================================================================================
// Handlers
// ====================================================================================

// UAVAuthentication handles the POST request for UAV authentication.

// AuthenticateUAV godoc
// @Summary Authenticate a UAV
// @Description Simulates the authentication process for a UAV and returns the authentication response.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param authInfo body models.UAVAuthInfo true "UAV Authentication Information"
// @Success 200 {object} models.UAVAuthResponse "Authentication successful"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 403 {object} models.UAVAuthFailure "Authentication failed (e.g., due to an invalid service level ID)"
// @Router /nnef-authentication/v1/uav-authentications [post]

func (c *NnefAuthController) UAVAuthentication(ctx *gin.Context) {
	var authInfo models.UAVAuthInfo
	if err := ctx.ShouldBindJSON(&authInfo); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// For demonstration, we'll simulate a failure based on a specific serviceLevelId.
	if authInfo.ServiceLevelId == "INVALID" {
		failureResponse := mock.MockUAVAuthFailure()
		ctx.JSON(http.StatusForbidden, failureResponse)
		return
	}

	// Simulate a successful authentication and generate a response.
	authResponse := mock.MockUAVAuthResponse(authInfo.Gpsi, authInfo.ServiceLevelId)

	// Simulate storing the successful authentication attempt
	id := authResponse.NotifyCorrId
	c.AuthStore.Lock()
	c.AuthStore.Data[id] = authResponse
	c.AuthStore.Unlock()

	// Since the OpenAPI spec has a callback, we'll simulate sending a notification.
	// In a real implementation, you would make an HTTP POST to the
	// authInfo.AuthNotificationURI with the AuthNotification payload.
	go func() {
		// This is a placeholder for the actual callback logic.
		// log.Printf("Sending authentication notification to %s for correlation ID %s", authInfo.AuthNotificationURI, authResponse.NotifyCorrId)
	}()

	ctx.JSON(http.StatusOK, authResponse)
}
