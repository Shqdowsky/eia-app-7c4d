package catalog

import "context"

type Repository interface {
	Products(ctx context.Context, p Params) ([]Product, int, error)
	Filters(ctx context.Context) (FilterOptions, error)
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
	return ProductList{Items: orEmpty(products), Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

func (s *Service) Filters(ctx context.Context) (FilterOptions, error) {
	options, err := s.repo.Filters(ctx)
	if err != nil {
		return FilterOptions{}, err
	}
	options.Platforms = orEmpty(options.Platforms)
	options.Regions = orEmpty(options.Regions)
	options.Genres = orEmpty(options.Genres)
	options.Countries = orEmpty(countryCounts(options.Regions))
	options.ProductTypes = orEmpty(options.ProductTypes)
	options.OperatingSystems = orEmpty(options.OperatingSystems)
	return options, nil
}

// orEmpty makes a nil slice encode as [] in JSON instead of null.
func orEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
