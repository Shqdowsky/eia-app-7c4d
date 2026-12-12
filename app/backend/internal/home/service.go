package home

import (
	"context"
	"strings"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

type Repository interface {
	Banners(ctx context.Context) ([]Banner, error)
	CategoryValues(ctx context.Context) ([]CategoryValue, error)
	BestSellers(ctx context.Context, productType string, limit int) ([]Product, error)
	Popular(ctx context.Context, productType string, limit int) ([]Product, error)
	Genres(ctx context.Context) ([]Genre, error)
}

// categories lists the category slider in display order.
var categories = []struct{ kind, value, icon string }{
	{"type", "Game", "game"},
	{"type", "DLC", "dlc"},
	{"type", "Software", "software"},
	{"type", "Game points", "game-points"},
	{"type", "eGift Cards", "egift-card"},
	{"type", "Gaming eCards", "gaming-ecard"},
	{"type", "Subscription", "subscription"},
	{"type", "Direct Top-up", "top-up"},
	{"platform", "Steam", "steam"},
	{"platform", "Xbox", "xbox"},
	{"platform", "PlayStation", "playstation"},
	{"platform", "Nintendo", "nintendo"},
	{"platform", "EA App", "ea-app"},
	{"platform", "Epic Games", "epic-games"},
}

type Service struct {
	repo         Repository
	mediaBaseURL string
}

func NewService(repo Repository, mediaBaseURL string) *Service {
	return &Service{repo: repo, mediaBaseURL: mediaBaseURL}
}

func (s *Service) Banners(ctx context.Context) ([]Banner, error) {
	banners, err := s.repo.Banners(ctx)
	for i := range banners {
		banners[i].ImageURL = s.mediaURL(banners[i].ImageURL)
		banners[i].ThumbURL = s.mediaURL(banners[i].ThumbURL)
	}
	return httpx.OrEmpty(banners), err
}

// mediaURL prefixes site paths. Absolute and "//host" URLs are left as they are.
func (s *Service) mediaURL(path string) string {
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
		return s.mediaBaseURL + path
	}
	return path
}

func (s *Service) Categories(ctx context.Context) ([]Category, error) {
	values, err := s.repo.CategoryValues(ctx)
	if err != nil {
		return nil, err
	}
	listed := map[CategoryValue]bool{}
	for _, v := range values {
		listed[v] = true
	}
	result := []Category{}
	for _, c := range categories {
		if listed[CategoryValue{c.kind, c.value}] {
			result = append(result, Category{Label: c.value, Kind: c.kind, Value: c.value, Icon: c.icon})
		}
	}
	return result, nil
}

func (s *Service) BestSellers(ctx context.Context, productType string, limit int) ([]Product, error) {
	products, err := s.repo.BestSellers(ctx, productType, limit)
	return httpx.OrEmpty(products), err
}

func (s *Service) Popular(ctx context.Context, productType string, limit int) ([]Product, error) {
	products, err := s.repo.Popular(ctx, productType, limit)
	return httpx.OrEmpty(products), err
}

func (s *Service) Genres(ctx context.Context) ([]Genre, error) {
	genres, err := s.repo.Genres(ctx)
	return httpx.OrEmpty(genres), err
}
