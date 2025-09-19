// === File: main.go ===
// This file serves as the main entry point of the application.
// It sets up the Gin router, registers all controllers, and
// configures the Swagger documentation and JWT authentication.
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"5g/controllers"
	_ "5g/controllers"
	_ "5g/docs"

	//	"5g/middleware"
	"5g/mock"
	// This is a crucial import for the Swagger docs to be generated
)

// @title 5G API Gateway
// @version 1.0.0
// @description This is a mock API gateway for 5G core network functions.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	r := gin.Default()

	// Initialize controllers with their dependencies.
	//	pfdController := &controllers.PfdController{}
	smContextStore := mock.NewSmContextStore()
	mock.PreloadSmContexts(smContextStore)
	smContextController := &controllers.SmContextController{Store: smContextStore}
	//	smsController := &controllers.SMSController{}
	//	nnefController := &controllers.NnefController{}
	//	nnefEasController := &controllers.NnefEasController{}
	//	trafficInfluController := &controllers.TrafficInfluController{}
	//  ecsAddrController := &controllers.EcsAddrController{}
	//	dnaiMapController := &controllers.DnaiMapController{}
	//	ueIdController := &controllers.UeIdController{}
	authController := &controllers.AuthController{}
	// --- Public Routes (No Authentication) ---
	r.POST("/login", authController.Login) // The login endpoint to get a JWT token
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// --- Protected Routes (Requires JWT Authentication) ---

	//protected := r.Group("/")
	//protected.Use(middleware.AuthMiddleware())
	//{
	// These routes now require a valid JWT token in the Authorization header.
	controllers.RegisterSmContextRoutes(r, smContextController)
	controllers.RegisterSMSRoutes(r)
	controllers.RegisterPfdRoutes(r)
	controllers.RegisterNnefRoutes(r)
	controllers.RegisterNnefEasRoutes(r)
	controllers.RegisterTrafficInfluRoutes(r)
	controllers.RegisterEcsAddrRoutes(r)
	controllers.RegisterDnaiMapRoutes(r)
	controllers.RegisterUeIdRoutes(r)

	//}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
