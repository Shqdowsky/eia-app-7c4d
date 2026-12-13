package payment

import (
	"errors"
	"testing"
)

func TestSimulated(t *testing.T) {
	tests := []struct {
		name   string
		charge Charge
		want   error
	}{
		{"card accepted", Charge{Method: MethodCard, TestCard: TestCardSuccess}, nil},
		{"card declined", Charge{Method: MethodCard, TestCard: TestCardDeclined}, ErrDeclined},
		{"paypal ignores the test card", Charge{Method: MethodPayPal, TestCard: TestCardDeclined}, nil},
		{"bank", Charge{Method: MethodBank}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := (Simulated{}).Pay(t.Context(), tt.charge); !errors.Is(err, tt.want) {
				t.Errorf("Pay = %v, want %v", err, tt.want)
			}
		})
	}
}
