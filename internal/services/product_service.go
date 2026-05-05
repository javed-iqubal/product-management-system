package services

import (
	"math"

	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/internal/repository"
	"gorm.io/gorm"
)

type ProductService struct {
	DB   *gorm.DB
	Repo *repository.ProductRepository
}

func NewProductService(db *gorm.DB) *ProductService {
	return &ProductService{
		DB:   db,
		Repo: repository.NewProductRepository(db),
	}
}

func (s *ProductService) Create(product *models.Product) error {
	return s.Repo.Create(product)
}

func (s *ProductService) GetByID(id uint) (*models.Product, error) {
	return s.Repo.GetByID(id)
}

func (s *ProductService) Delete(id uint) error {
	return s.Repo.Delete(id)
}

func (s *ProductService) Update(product *models.Product) error {
	return s.Repo.Update(product)
}

func (s *ProductService) List(page, limit int, category string, minPrice, maxPrice string) ([]models.Product, int64, int64, error) {

	var products []models.Product
	var total int64

	query := s.DB.Model(&models.Product{}).Preload("Category")

	if category != "" {
		query = query.Where("category_id = ?", category)
	}

	if minPrice != "" {
		query = query.Where("price >= ?", minPrice)
	}

	if maxPrice != "" {
		query = query.Where("price <= ?", maxPrice)
	}

	query.Count(&total)

	offset := (page - 1) * limit

	err := query.Offset(offset).
		Limit(limit).
		Order("id desc").
		Find(&products).Error

	totalPages := int64(math.Ceil(float64(total) / float64(limit)))

	return products, total, totalPages, err
}
