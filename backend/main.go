package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"voucher-backend/config"
	"voucher-backend/db"
	"voucher-backend/helpers"
	"voucher-backend/routes"
)

func main() {
	cfg := config.Load()

	if err := db.Open(cfg.DBPath); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(helpers.CORS(cfg.AllowedOrigin))
	routes.Register(r)

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
