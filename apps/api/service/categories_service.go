package service

import (
	"context"
	"fmt"

	"github.com/Darinson16/links_project/apps/api/models"
)

type CategoryService struct {
	repo models.CategoryInput
}

func NewCategoriesService(repo models.CategoryInput) models.CategoryOutput {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) GetAll(ctx context.Context) (*[]models.Category, error) {
	return s.repo.GetAll(ctx)
}

func (s *CategoryService) Create(ctx context.Context, category *models.Category) (int64, error) {
	if category == nil {
		return 0, fmt.Errorf("Category data cannot be empty.")
	}

	return s.repo.Create(ctx, category)
}

func (s *CategoryService) Update(ctx context.Context, category *models.Category, id int32) (*models.Category, error) {
	if id == 0 {
		return nil, fmt.Errorf("There is not provided Id.")
	}

	if category == nil {
		return nil, fmt.Errorf("Category data cannot be empty.")
	}

	return s.repo.Update(ctx, category, id)
}

func (s *CategoryService) Delete(ctx context.Context, id int32) error {
	if id == 0 {
		return fmt.Errorf("There is not provided Id.")
	}

	return s.repo.Delete(ctx, id)
}
