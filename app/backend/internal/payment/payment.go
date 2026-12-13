// Package payment charges an order. Only a simulation exists: no money moves (D9, D122).
package payment

import (
	"context"
	"errors"
)

const (
	MethodCard   = "card"
	MethodPayPal = "paypal"
	MethodBank   = "bank"

	TestCardSuccess  = "success"
	TestCardDeclined = "declined"
)

var ErrDeclined = errors.New("the payment was declined")

// Charge is what a provider is asked to take. TestCard is only read for MethodCard.
type Charge struct {
	Method      string
	TestCard    string
	AmountCents int
	Currency    string
}

type PaymentProvider interface {
	Pay(ctx context.Context, charge Charge) error
}

// Simulated declines the declined test card and accepts everything else.
type Simulated struct{}

func (Simulated) Pay(_ context.Context, charge Charge) error {
	if charge.Method == MethodCard && charge.TestCard == TestCardDeclined {
		return ErrDeclined
	}
	return nil
}
