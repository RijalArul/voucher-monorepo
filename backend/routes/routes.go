package routes

import (
	"github.com/gin-gonic/gin"

	"voucher-backend/controllers"
)

// Register wires every route onto the router.
func Register(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		api.GET("/aircrafts", controllers.HandleGetAircrafts)
		api.POST("/check", controllers.HandleCheck)
		api.POST("/generate", controllers.HandleGenerate)
	}
}
