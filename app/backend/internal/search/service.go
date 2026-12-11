package search

import (
	"context"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

type Repository interface {
	Search(ctx context.Context, p Params) ([]Product, int, error)
	Suggest(ctx context.Context, query string) ([]SuggestItem, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Search(ctx context.Context, p Params) (ProductList, error) {
	items, total, err := s.repo.Search(ctx, p)
	if err != nil {
		return ProductList{}, err
	}
	return ProductList{Items: httpx.OrEmpty(items), Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

func (s *Service) Suggest(ctx context.Context, query string) (Suggestions, error) {
	items, err := s.repo.Suggest(ctx, query)
	if err != nil {
		return Suggestions{}, err
	}
	return Suggestions{Items: httpx.OrEmpty(items)}, nil
}
