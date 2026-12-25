package config

import "testing"

func TestLoadIndexerEnabled(t *testing.T) {
	for key, value := range map[string]string{
		"DATABASE_URL":      "postgres://user:pass@localhost:5432/tuitio",
		"SOROBAN_RPC_URL":   "https://rpc.example",
		"REGISTRY_CONTRACT": "registry",
		"ESCROW_CONTRACT":   "escrow",
	} {
		t.Setenv(key, value)
	}

	tests := []struct {
		name    string
		value   string
		want    bool
		wantErr bool
	}{
		{name: "default enabled", want: true},
		{name: "disabled", value: "false", want: false},
		{name: "invalid value", value: "sometimes", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("INDEXER_ENABLED", tt.value)
			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.IndexerEnabled != tt.want {
				t.Errorf("IndexerEnabled = %v, want %v", cfg.IndexerEnabled, tt.want)
			}
		})
	}
}
