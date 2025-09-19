// === File: controllers/AuthController.go ===
// This file contains the controller for handling user authentication
// and JWT token generation.
package controllers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Define a JWT secret key for signing the tokens.
// In a real application, this should be a secure, environment-specific variable.
var jwtKey = []byte("super_secret_key_that_is_long_and_secure")

// AuthController manages authentication endpoints.
type AuthController struct{}

// LoginRequest is the struct for the login request body.
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthJWT godoc
// @Summary Authenticate user and get a JWT token
// @Description Logs in a user with a mock username and password and returns a JWT token.
// @Tags Authentication
// @Accept  json
// @Produce  json
// @Param   request  body  LoginRequest  true  "Login credentials"
// @Success 200 {object} map[string]string "Successful authentication"
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// --- Mock Authentication Logic ---
	// In a real application, you would validate credentials against a database.
	// We'll use a hardcoded username and password for this example.
	if req.Username != "testuser" || req.Password != "password123" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	// --- End Mock Authentication Logic ---

	// Define the claims for the JWT.
	claims := jwt.MapClaims{
		"username": req.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // Token expires in 24 hours
	}

	// Create the JWT token.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		log.Printf("Failed to sign token: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create token"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": tokenString})
}
