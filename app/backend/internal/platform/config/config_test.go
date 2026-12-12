package config

import (
	"strings"
	"testing"
)

const testSecret = "test-only-secret-of-at-least-32-bytes"

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "JWT_SECRET": testSecret},
			want: Config{Env: "development", Port: 8080, DatabaseURL: "postgres://db", WebDir: "../frontend/dist", JWTSecret: testSecret},
		},
		{
			name: "overrides",
			env: map[string]string{
				"APP_ENV":      "production",
				"PORT":         "3000",
				"DATABASE_URL": "postgres://db?sslmode=require",
				"WEB_DIR":      "/app/web",
				"JWT_SECRET":   testSecret,
			},
			want: Config{Env: "production", Port: 3000, DatabaseURL: "postgres://db?sslmode=require", WebDir: "/app/web", JWTSecret: testSecret},
		},
		{
			name:    "missing database url",
			env:     map[string]string{"JWT_SECRET": testSecret},
			wantErr: true,
		},
		{
			name:    "port is not a number",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "PORT": "abc", "JWT_SECRET": testSecret},
			wantErr: true,
		},
		{
			name:    "port out of range",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "PORT": "70000", "JWT_SECRET": testSecret},
			wantErr: true,
		},
		{
			name:    "unknown app env",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "APP_ENV": "staging", "JWT_SECRET": testSecret},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv restores the old value after the test; empty means "unset" for this code.
			for _, key := range []string{"APP_ENV", "PORT", "DATABASE_URL", "WEB_DIR", "MEDIA_BASE_URL", "JWT_SECRET"} {
				t.Setenv(key, tt.env[key])
			}

			got, err := FromEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAddrAndIsProduction(t *testing.T) {
	cfg := Config{Env: EnvProduction, Port: 9000}
	if cfg.Addr() != ":9000" {
		t.Errorf("Addr() = %q", cfg.Addr())
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false")
	}
}

func TestJWTSecret(t *testing.T) {
	tests := []struct {
		name    string
		secret  string
		wantErr bool
	}{
		{"missing", "", true},
		{"31 bytes", strings.Repeat("a", 31), true},
		{"32 bytes", strings.Repeat("a", 32), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", "")
			t.Setenv("PORT", "")
			t.Setenv("DATABASE_URL", "postgres://db")
			t.Setenv("MEDIA_BASE_URL", "")
			t.Setenv("JWT_SECRET", tt.secret)

			got, err := FromEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Errorf("error %q does not name the variable", err)
			}
			if err == nil && got.JWTSecret != tt.secret {
				t.Error("JWTSecret was not loaded")
			}
		})
	}
}

func TestMediaBaseURL(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantErr bool
	}{
		{value: "", want: ""},
		{value: "http://localhost:5173/", want: "http://localhost:5173"},
		{value: "https://example.com", want: "https://example.com"},
		{value: "localhost:5173", wantErr: true},
		{value: "ftp://x", wantErr: true},
		{value: "https://", wantErr: true},
		{value: "https://x.com?a=1", wantErr: true},
		{value: "https://x.com#a", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Setenv("APP_ENV", "")
			t.Setenv("PORT", "")
			t.Setenv("DATABASE_URL", "postgres://db")
			t.Setenv("MEDIA_BASE_URL", tt.value)
			t.Setenv("JWT_SECRET", testSecret)

			got, err := FromEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "MEDIA_BASE_URL") {
				t.Errorf("error %q does not name the variable", err)
			}
			if got.MediaBaseURL != tt.want {
				t.Errorf("MediaBaseURL = %q, want %q", got.MediaBaseURL, tt.want)
			}
		})
	}
}
