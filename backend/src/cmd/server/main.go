package main

import (
	"log"
	"channel-dispute-workbench/src/config"
	"channel-dispute-workbench/src/database"
	"channel-dispute-workbench/src/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	
	gin.SetMode(cfg.GinMode)
	router := gin.Default()
	
	routes.Setup(router, db, cfg)
	
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
