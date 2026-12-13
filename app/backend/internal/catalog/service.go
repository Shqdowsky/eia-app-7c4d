package catalog

import (
	"context"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

type Repository interface {
	Products(ctx context.Context, p Params) ([]Product, int, error)
	Product(ctx context.Context, slug string) (ProductDetail, error)
	Filters(ctx context.Context, query string) (FilterOptions, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, p Params) (ProductList, error) {
	products, total, err := s.repo.Products(ctx, p)
	if err != nil {
		return ProductList{}, err
	}
	return ProductList{Items: httpx.OrEmpty(products), Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

func (s *Service) Product(ctx context.Context, slug string) (ProductDetail, error) {
	detail, err := s.repo.Product(ctx, slug)
	if err != nil {
		return ProductDetail{}, err
	}
	detail.OperatingSystems = httpx.OrEmpty(detail.OperatingSystems)
	detail.Offers = httpx.OrEmpty(detail.Offers)
	detail.Currency = currencyEUR
	if len(detail.Offers) > 0 {
		detail.PriceFromCents = &detail.Offers[0].PriceCents
		detail.Currency = detail.Offers[0].Currency
	}
	return detail, nil
}

func (s *Service) Filters(ctx context.Context, query string) (FilterOptions, error) {
	options, err := s.repo.Filters(ctx, query)
	if err != nil {
		return FilterOptions{}, err
	}
	options.Platforms = httpx.OrEmpty(options.Platforms)
	options.Regions = httpx.OrEmpty(options.Regions)
	options.Genres = httpx.OrEmpty(options.Genres)
	options.Countries = httpx.OrEmpty(countryCounts(options.Regions))
	options.ProductTypes = httpx.OrEmpty(options.ProductTypes)
	options.OperatingSystems = httpx.OrEmpty(options.OperatingSystems)
	return options, nil
}
