package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/javed-iqubal/product-management-system/internal/api/handlers"
	"github.com/javed-iqubal/product-management-system/internal/services"
	"gorm.io/gorm"
)

func Setup(r *gin.Engine, db *gorm.DB) {

	// services
	productService := services.NewProductService(db)
	categoryService := services.NewCategoryService(db)

	// handlers
	productHandler := handlers.NewProductHandler(productService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	v1 := r.Group("/api/v1")
	{
		// Product APIs
		products := v1.Group("/products")
		{
			products.POST("", productHandler.Create)
			products.GET("", productHandler.List)
			products.GET("/:id", productHandler.GetByID)
			products.PUT("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
		}

		// Category APIs
		categories := v1.Group("/categories")
		{
			categories.POST("", categoryHandler.Create)
			categories.GET("", categoryHandler.List)
			categories.GET("/:id", categoryHandler.GetByID)
			categories.PUT("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}
	}
}
