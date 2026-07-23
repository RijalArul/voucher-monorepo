package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"voucher-backend/config"
	"voucher-backend/routes"
)

func main() {
	cfg := config.Load()

	r := gin.Default()
	routes.Register(r)

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
