package main

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Derikklok/go-inventory/internal/config"
	"github.com/Derikklok/go-inventory/internal/modules/inventory"
)

func main() {
	godotenv.Load()

	config.ConncetDatabase()

	// Auto migrate
	config.DB.AutoMigrate(&inventory.InventoryItem{})

	repo := inventory.NewRepository(config.DB)
	service := inventory.NewService(repo)
	controller := inventory.NewController(service)

	r := gin.Default()
	r.Use(cors.Default())

	inventory.RegisterRoutes(r, controller)

	r.Run(":" + os.Getenv("PORT"))
}
