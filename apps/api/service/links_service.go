package service

import (
	"context"
	"fmt"

	"github.com/Darinson16/links_project/apps/api/models"
)

type LinkService struct {
	repo models.LinksInput
}

func NewLinksService(repo models.LinksInput) models.LinksOutput {
	return &LinkService{repo: repo}
}

func (s *LinkService) GetAll(ctx context.Context) (*[]models.Links, error) {
	return s.repo.GetAll(ctx)
}

func (s *LinkService) Create(ctx context.Context, link *models.Links) (int64, error) {
	if link == nil {
		return 0, fmt.Errorf("Link data cannot be empty.")
	}

	return s.repo.Create(ctx, link)
}

func (s *LinkService) Update(ctx context.Context, link *models.Links, id int32) (*models.Links, error) {
	if id == 0 {
		return nil, fmt.Errorf("There is not provided Id.")
	}

	if link == nil {
		return nil, fmt.Errorf("Link data cannot be empty.")
	}

	return s.repo.Update(ctx, link, id)
}

func (s *LinkService) Delete(ctx context.Context, id int32) error {
	if id == 0 {
		return fmt.Errorf("There is not provided Id.")
	}

	return s.repo.Delete(ctx, id)
}
