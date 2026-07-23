package helpers

import (
	"github.com/gin-gonic/gin"

	"voucher-backend/types"
)

// WriteJSON writes a successful JSON payload.
func WriteJSON(c *gin.Context, status int, body any) {
	c.JSON(status, body)
}

// WriteError writes the shared error envelope.
func WriteError(c *gin.Context, status int, message string) {
	c.JSON(status, types.ErrorResponse{Error: message})
}
