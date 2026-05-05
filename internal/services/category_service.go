package services

import (
	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/internal/repository"
	"gorm.io/gorm"
)

type CategoryService struct {
	Repo *repository.CategoryRepository
}

func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{
		Repo: repository.NewCategoryRepository(db),
	}
}

func (s *CategoryService) Create(category *models.Category) error {
	return s.Repo.Create(category)
}

func (s *CategoryService) GetAll() ([]models.Category, error) {
	return s.Repo.GetAll()
}

func (s *CategoryService) GetByID(id uint) (*models.Category, error) {
	return s.Repo.GetByID(id)
}

func (s *CategoryService) Update(category *models.Category) error {
	return s.Repo.Update(category)
}

func (s *CategoryService) Delete(id uint) error {
	return s.Repo.Delete(id)
}
