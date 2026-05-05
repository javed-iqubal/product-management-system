package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/javed-iqubal/product-management-system/internal/api/routes"
	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/pkg/config"
	"github.com/javed-iqubal/product-management-system/pkg/database"
)

func main() {

	cfg := config.Load()

	db := database.Connect(cfg)

	db.AutoMigrate(
		&models.Category{},
		&models.Product{},
	)

	r := gin.Default()

	routes.Setup(r, db)

	log.Println("REST API running on :" + cfg.AppPort)

	r.Run(":" + cfg.AppPort)
}
