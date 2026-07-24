package helpers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS allows the frontend dev server (and any configured origin) to call the
// API from a different port. Hand-rolled instead of pulling a dependency: the
// API is small and the policy is a fixed allow-list of methods and headers.
func CORS(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
