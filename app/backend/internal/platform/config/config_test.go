package config

import "testing"

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			env:  map[string]string{"DATABASE_URL": "postgres://db"},
			want: Config{Env: "development", Port: 8080, DatabaseURL: "postgres://db", WebDir: "../frontend/dist"},
		},
		{
			name: "overrides",
			env: map[string]string{
				"APP_ENV":      "production",
				"PORT":         "3000",
				"DATABASE_URL": "postgres://db?sslmode=require",
				"WEB_DIR":      "/app/web",
			},
			want: Config{Env: "production", Port: 3000, DatabaseURL: "postgres://db?sslmode=require", WebDir: "/app/web"},
		},
		{
			name:    "missing database url",
			env:     map[string]string{},
			wantErr: true,
		},
		{
			name:    "port is not a number",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "PORT": "abc"},
			wantErr: true,
		},
		{
			name:    "port out of range",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "PORT": "70000"},
			wantErr: true,
		},
		{
			name:    "unknown app env",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "APP_ENV": "staging"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv restores the old value after the test; empty means "unset" for this code.
			for _, key := range []string{"APP_ENV", "PORT", "DATABASE_URL", "WEB_DIR"} {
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
