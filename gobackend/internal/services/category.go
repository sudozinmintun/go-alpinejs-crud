package services

import (
	"errors"
	"strings"

	"gobackend/internal/models"
	"gobackend/internal/repositories"

	"github.com/gosimple/slug"
)

type CategoryService interface {
	GetAllCategories(page, pageSize int, search string) ([]models.Category, int64, error)
	GetCategoryByID(id uint) (*models.Category, error)
	GetCategoryBySlug(slug string) (*models.Category, error)
	CreateCategory(req models.CategoryRequest) (*models.Category, error)
	UpdateCategory(id uint, req models.CategoryRequest) (*models.Category, error)
	DeleteCategory(id uint) error
}

type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) GetAllCategories(page, pageSize int, search string) ([]models.Category, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return s.categoryRepo.FindAll(page, pageSize, search)
}

func (s *categoryService) GetCategoryByID(id uint) (*models.Category, error) {
	if id == 0 {
		return nil, errors.New("invalid category ID")
	}
	return s.categoryRepo.FindByID(id)
}

func (s *categoryService) GetCategoryBySlug(slug string) (*models.Category, error) {
	if slug == "" {
		return nil, errors.New("slug is required")
	}
	return s.categoryRepo.FindBySlug(slug)
}

func (s *categoryService) CreateCategory(req models.CategoryRequest) (*models.Category, error) {
	// Validate parent category exists if provided
	if req.ParentID != nil && *req.ParentID > 0 {
		_, err := s.categoryRepo.FindByID(*req.ParentID)
		if err != nil {
			return nil, errors.New("parent category not found")
		}
	}

	// Check if category name already exists
	exists, err := s.categoryRepo.ExistsByName(req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("category name already exists")
	}

	// Generate slug
	categorySlug := slug.Make(req.Name)

	// Check if slug already exists
	slugExists, err := s.categoryRepo.ExistsBySlug(categorySlug, 0)
	if err != nil {
		return nil, err
	}
	if slugExists {
		// Append timestamp to make slug unique
		categorySlug = categorySlug + "-" + strings.ToLower(string("123123"))
	}

	category := &models.Category{
		Name:        req.Name,
		Slug:        categorySlug,
		Description: req.Description,
		ParentID:    req.ParentID,
		IsActive:    req.IsActive,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	// Return the created category with relations
	return s.categoryRepo.FindByID(category.ID)
}

func (s *categoryService) UpdateCategory(id uint, req models.CategoryRequest) (*models.Category, error) {
	// Get existing category
	existingCategory, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Validate parent category exists if provided
	if req.ParentID != nil && *req.ParentID > 0 {
		if *req.ParentID == id {
			return nil, errors.New("category cannot be its own parent")
		}
		_, err := s.categoryRepo.FindByID(*req.ParentID)
		if err != nil {
			return nil, errors.New("parent category not found")
		}
	}

	// Check if category name already exists (excluding current category)
	if req.Name != existingCategory.Name {
		exists, err := s.categoryRepo.ExistsByName(req.Name, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("category name already exists")
		}
	}

	// Update fields
	existingCategory.Name = req.Name
	existingCategory.Description = req.Description
	existingCategory.ParentID = req.ParentID
	existingCategory.IsActive = req.IsActive

	// Generate new slug if name changed
	if req.Name != existingCategory.Name {
		categorySlug := slug.Make(req.Name)
		slugExists, err := s.categoryRepo.ExistsBySlug(categorySlug, id)
		if err != nil {
			return nil, err
		}
		if !slugExists {
			existingCategory.Slug = categorySlug
		}
	}

	if err := s.categoryRepo.Update(existingCategory); err != nil {
		return nil, err
	}

	// Return updated category with relations
	return s.categoryRepo.FindByID(id)
}

func (s *categoryService) DeleteCategory(id uint) error {
	if id == 0 {
		return errors.New("invalid category ID")
	}
	return s.categoryRepo.Delete(id)
}
