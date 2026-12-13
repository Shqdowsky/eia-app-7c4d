package constants

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type sharedFile struct {
	Events struct {
		CartInvalidated   string `json:"cartInvalidated"`
		OrdersInvalidated string `json:"ordersInvalidated"`
	} `json:"events"`
	AuthCookieName string `json:"authCookieName"`
	CartCookieName string `json:"cartCookieName"`
}

// Tests run in this package folder: app/backend/internal/platform/constants.
func TestMatchesSharedConstants(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "shared", "constants.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read shared constants: %v", err)
	}

	var shared sharedFile
	if err := json.Unmarshal(data, &shared); err != nil {
		t.Fatalf("parse shared constants: %v", err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"cartInvalidated", EventCartInvalidated, shared.Events.CartInvalidated},
		{"ordersInvalidated", EventOrdersInvalidated, shared.Events.OrdersInvalidated},
		{"authCookieName", AuthCookieName, shared.AuthCookieName},
		{"cartCookieName", CartCookieName, shared.CartCookieName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("Go constant = %q, constants.json = %q", tt.got, tt.want)
			}
		})
	}
}
