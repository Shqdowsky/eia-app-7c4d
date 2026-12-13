package orders

import (
	"context"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
)

type Repository interface {
	// Checkout runs in one transaction. approve picks the lines to buy and their total,
	// and pay is called once their keys are held. An error from either changes nothing.
	Checkout(ctx context.Context, userID int64, method string,
		approve func([]Line) ([]Line, int, error), pay func(totalCents int) error) (Order, error)
	Orders(ctx context.Context, userID int64) ([]Order, error)
	Order(ctx context.Context, userID, orderID int64) (Order, error)
}

// Notifier tells a user's open tabs that something changed.
type Notifier interface {
	Notify(userID int64, event string)
}

type Service struct {
	repo     Repository
	payments payment.PaymentProvider
	notifier Notifier
}

func NewService(repo Repository, payments payment.PaymentProvider, notifier Notifier) *Service {
	return &Service{repo: repo, payments: payments, notifier: notifier}
}

// Checkout buys the available lines of the user's cart.
func (s *Service) Checkout(ctx context.Context, userID int64, p Payment) (Order, error) {
	approve := func(lines []Line) ([]Line, int, error) {
		var buy []Line
		total := 0
		for _, line := range lines {
			if line.Active && line.Stock >= line.Quantity {
				buy = append(buy, line)
				total += line.PriceCents * line.Quantity
			}
		}
		switch {
		case len(buy) == 0:
			return nil, 0, ErrCartEmpty
		case total != p.ExpectedCents:
			return nil, 0, ErrCartChanged
		}
		return buy, total, nil
	}
	pay := func(totalCents int) error {
		return s.payments.Pay(ctx, payment.Charge{
			Method: p.Method, TestCard: p.TestCard, AmountCents: totalCents, Currency: currencyEUR,
		})
	}

	order, err := s.repo.Checkout(ctx, userID, p.Method, approve, pay)
	if err != nil {
		return Order{}, err
	}
	s.notifier.Notify(userID, constants.EventCartInvalidated)
	s.notifier.Notify(userID, constants.EventOrdersInvalidated)
	return order, nil
}

// Orders returns the user's orders, newest first.
func (s *Service) Orders(ctx context.Context, userID int64) ([]Order, error) {
	return s.repo.Orders(ctx, userID)
}

func (s *Service) Order(ctx context.Context, userID, orderID int64) (Order, error) {
	return s.repo.Order(ctx, userID, orderID)
}
