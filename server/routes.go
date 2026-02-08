package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *Application) registerRoutes(router *gin.Engine) {

	// handlers
	testsHandler := app.testsHandler()

	// middleware
	authMiddleware := app.authMiddleware()

	// Define a health check route
	router.GET("/health_check", HealthCheck)

	testsGroup := router.Group("/api/v1/tests")
	{
		testsGroup.POST("", authMiddleware.Authenticate, testsHandler.CreateTest)
		testsGroup.GET("", authMiddleware.Authenticate, testsHandler.FetchTests)
		testsGroup.GET("/:testID", authMiddleware.Authenticate, testsHandler.FetchTestExecutions)
	}

}

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{})
}
