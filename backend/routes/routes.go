package routes

import "github.com/gin-gonic/gin"

// Register wires every route onto the router.
// Handlers are attached to the /api group in later issues.
func Register(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.Group("/api")
}
