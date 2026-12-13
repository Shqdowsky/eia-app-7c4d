package cart

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	maxPerOffer   = 10
	maxLines      = 20
	guestLifetime = 30 * 24 * time.Hour
)

type Repository interface {
	Items(ctx context.Context, owner Owner) ([]Item, error)
	SetQuantity(ctx context.Context, owner Owner, offerID int64, rule func(Line) (int, error)) error
	Remove(ctx context.Context, owner Owner, offerID int64) error
	Merge(ctx context.Context, userID int64, tokenHash []byte) error
	DeleteStaleGuests(ctx context.Context, before time.Time) (int64, error)
}

// Notifier tells a user's open tabs that something changed.
type Notifier interface {
	Notify(userID int64, event string)
}

type Service struct {
	repo     Repository
	notifier Notifier
}

func NewService(repo Repository, notifier Notifier) *Service {
	return &Service{repo: repo, notifier: notifier}
}

// changed is called after a committed write. Guests have no connection.
func (s *Service) changed(userID int64) {
	if userID != 0 {
		s.notifier.Notify(userID, constants.EventCartInvalidated)
	}
}

// Get returns the cart with availability and totals worked out from the current offers.
func (s *Service) Get(ctx context.Context, owner Owner) (Cart, error) {
	items, err := s.repo.Items(ctx, owner)
	if err != nil {
		return Cart{}, err
	}
	cart := Cart{Items: httpx.OrEmpty(items), Currency: currencyEUR}
	for i := range cart.Items {
		item := &cart.Items[i]
		item.MaxQuantity = maxQuantity(item.Active, item.Stock)
		item.LineTotalCents = item.PriceCents * item.Quantity
		item.Available = item.Active && item.Stock >= item.Quantity
		if item.Available {
			cart.Count += item.Quantity
			cart.TotalCents += item.LineTotalCents
		}
	}
	return cart, nil
}

// Add puts one more of the offer into the cart.
func (s *Service) Add(ctx context.Context, owner Owner, offerID int64) (Cart, error) {
	err := s.repo.SetQuantity(ctx, owner, offerID, func(line Line) (int, error) {
		switch {
		case !line.OfferExists:
			return 0, ErrOfferNotFound
		case maxQuantity(line.Active, line.Stock) == 0:
			return 0, ErrOutOfStock
		case line.Quantity == 0 && line.Lines >= maxLines:
			return 0, ErrCartFull
		case line.Quantity >= maxQuantity(line.Active, line.Stock):
			return 0, ErrQuantityLimit
		}
		return line.Quantity + 1, nil
	})
	if err != nil {
		return Cart{}, err
	}
	s.changed(owner.UserID)
	return s.Get(ctx, owner)
}

// SetQuantity changes a line that is already in the cart. quantity is at least 1.
func (s *Service) SetQuantity(ctx context.Context, owner Owner, offerID int64, quantity int) (Cart, error) {
	if owner.UserID == 0 && owner.TokenHash == nil {
		return Cart{}, ErrNotInCart
	}
	err := s.repo.SetQuantity(ctx, owner, offerID, func(line Line) (int, error) {
		switch {
		case line.Quantity == 0:
			return 0, ErrNotInCart
		case maxQuantity(line.Active, line.Stock) == 0:
			return 0, ErrOutOfStock
		case quantity > maxQuantity(line.Active, line.Stock):
			return 0, ErrQuantityLimit
		}
		return quantity, nil
	})
	if err != nil {
		return Cart{}, err
	}
	s.changed(owner.UserID)
	return s.Get(ctx, owner)
}

func (s *Service) Remove(ctx context.Context, owner Owner, offerID int64) (Cart, error) {
	if err := s.repo.Remove(ctx, owner, offerID); err != nil {
		return Cart{}, err
	}
	s.changed(owner.UserID)
	return s.Get(ctx, owner)
}

// Merge moves the guest cart named by token into the user's cart.
func (s *Service) Merge(ctx context.Context, userID int64, token string) error {
	if err := s.repo.Merge(ctx, userID, hashToken(token)); err != nil {
		return err
	}
	s.changed(userID)
	return nil
}

func (s *Service) DeleteStaleGuests(ctx context.Context) (int64, error) {
	return s.repo.DeleteStaleGuests(ctx, time.Now().Add(-guestLifetime))
}

func maxQuantity(active bool, stock int) int {
	if !active {
		return 0
	}
	return min(maxPerOffer, stock)
}

// newToken is the secret that names a guest's cart. Only its hash is stored.
func newToken() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
