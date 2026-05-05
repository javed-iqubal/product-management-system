package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/javed-iqubal/product-management-system/internal/dto"
	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/internal/services"
)

type CategoryHandler struct {
	Service *services.CategoryService
}

func NewCategoryHandler(s *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: s}
}

func (h *CategoryHandler) Create(c *gin.Context) {

	var req dto.CreateCategoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, dto.APIResponse{Message: err.Error()})
		return
	}

	category := models.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.Service.Create(&category); err != nil {
		c.JSON(500, dto.APIResponse{Message: err.Error()})
		return
	}

	c.JSON(201, dto.APIResponse{Data: category})
}

func (h *CategoryHandler) List(c *gin.Context) {

	data, err := h.Service.GetAll()
	if err != nil {
		c.JSON(500, dto.APIResponse{Message: err.Error()})
		return
	}

	c.JSON(200, dto.APIResponse{Data: data})
}

func (h *CategoryHandler) GetByID(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	data, err := h.Service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, dto.APIResponse{Message: "Category not found"})
		return
	}

	c.JSON(200, dto.APIResponse{Data: data})
}

func (h *CategoryHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	category, err := h.Service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, dto.APIResponse{Message: "Not found"})
		return
	}

	var req dto.UpdateCategoryRequest
	c.ShouldBindJSON(&req)

	category.Name = req.Name
	category.Description = req.Description

	h.Service.Update(category)

	c.JSON(200, dto.APIResponse{Data: category})
}

func (h *CategoryHandler) Delete(c *gin.Context) {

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
