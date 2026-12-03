package service

import (
	"context"
	"fmt"

	"github.com/Darinson16/links_project/apps/api/models"
)

type LinkService struct {
	repo models.LinkInput
}

func NewLinksService(repo models.LinkInput) models.LinkOutput {
	return &LinkService{repo: repo}
}

func (s *LinkService) GetAll(ctx context.Context) (*[]models.Link, error) {
	return s.repo.GetAll(ctx)
}

func (s *LinkService) Create(ctx context.Context, link *models.Link) (int64, error) {
	if link == nil {
		return 0, fmt.Errorf("Link data cannot be empty.")
	}

	return s.repo.Create(ctx, link)
}

func (s *LinkService) Update(ctx context.Context, link *models.Link, id int32) (*models.Link, error) {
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
