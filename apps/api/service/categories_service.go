package service

import (
	"context"
	"fmt"

	"github.com/Darinson16/links_project/apps/api/models"
)

type CategoriesService struct {
	repo models.CategoriesInput
}

func NewCategoriesService(repo models.CategoriesInput) models.CategoriesOutput {
	return &CategoriesService{repo: repo}
}

func (s *CategoriesService) GetAll(ctx context.Context) (*[]models.Categories, error) {
	return s.repo.GetAll(ctx)
}

func (s *CategoriesService) Create(ctx context.Context, category *models.Categories) (int64, error) {
	if category == nil {
		return 0, fmt.Errorf("Category data cannot be empty.")
	}

	return s.repo.Create(ctx, category)
}

func (s *CategoriesService) Update(ctx context.Context, category *models.Categories, id int32) (*models.Categories, error) {
	if id == 0 {
		return nil, fmt.Errorf("There is not provided Id.")
	}

	if category == nil {
		return nil, fmt.Errorf("Category data cannot be empty.")
	}

	return s.repo.Update(ctx, category, id)
}

func (s *CategoriesService) Delete(ctx context.Context, id int32) error {
	if id == 0 {
		return fmt.Errorf("There is not provided Id.")
	}

	return s.repo.Delete(ctx, id)
}
