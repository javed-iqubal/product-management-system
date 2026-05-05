package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/javed-iqubal/product-management-system/internal/dto"
	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/internal/services"
)

type ProductHandler struct {
	Service *services.ProductService
}

func NewProductHandler(s *services.ProductService) *ProductHandler {
	return &ProductHandler{Service: s}
}

func (h *ProductHandler) Create(c *gin.Context) {

	var req dto.CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{
			Message: err.Error(),
		})
		return
	}

	product := models.Product{
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quantity:    req.Quantity,
		CategoryID:  req.CategoryID,
	}

	if err := h.Service.Create(&product); err != nil {
		c.JSON(500, dto.APIResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{
		Data: product,
	})
}

func (h *ProductHandler) GetByID(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	product, err := h.Service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, dto.APIResponse{Message: "Product not found"})
		return
	}

	c.JSON(200, dto.APIResponse{Data: product})
}

func (h *ProductHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	err := h.Service.Delete(uint(id))
	if err != nil {
		c.JSON(500, dto.APIResponse{Message: err.Error()})
		return
	}

	c.JSON(200, dto.APIResponse{
		Message: "Deleted successfully",
	})
}

func (h *ProductHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	product, err := h.Service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, dto.APIResponse{Message: "Not found"})
		return
	}

	var req dto.UpdateProductRequest
	c.ShouldBindJSON(&req)

	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Quantity = req.Quantity
	product.CategoryID = req.CategoryID

	h.Service.Update(product)

	c.JSON(200, dto.APIResponse{
		Data: product,
	})
}

func (h *ProductHandler) List(c *gin.Context) {

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	category := c.Query("category")
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")

	products, total, totalPages, err :=
		h.Service.List(page, limit, category, minPrice, maxPrice)

	if err != nil {
		c.JSON(500, dto.APIResponse{Message: err.Error()})
		return
	}

	c.JSON(200, dto.APIResponse{
		Data: products,
		Pagination: &dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}
