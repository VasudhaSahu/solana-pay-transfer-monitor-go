package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesDotEnvFromParentDirectory(t *testing.T) {
	unsetEnv(t,
		"SOLANA_NETWORK",
		"SOLANA_RPC_URL",
		"SOLANA_WS_URL",
		"SOLANA_PAYER_KEYPAIR",
		"SOLANA_DEVNET_ID_KEYPAIR",
		"SOLANA_RECIPIENT_KEYPAIR",
		"SOLANA_RECIPIENT_PUBKEY",
	)

	tmpDir := t.TempDir()
	workspaceDir := filepath.Join(tmpDir, "workspace")
	childDir := filepath.Join(workspaceDir, "cmd", "demo")
	if err := os.MkdirAll(childDir, 0o755); err != nil {
		t.Fatalf("create temp dirs: %v", err)
	}

	envContent := "SOLANA_PAYER_KEYPAIR=./keys/customer_id.json\nSOLANA_RECIPIENT_KEYPAIR=./keys/receiver_id.json\n"
	if err := os.WriteFile(filepath.Join(workspaceDir, ".env"), []byte(envContent), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get cwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(cwd)
	}()

	if err := os.Chdir(childDir); err != nil {
		t.Fatalf("chdir to child dir: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	expectedPayerPath := filepath.Join(workspaceDir, "keys", "customer_id.json")
	if cfg.PayerKeypairPath != expectedPayerPath {
		t.Fatalf("unexpected sender path: got %q want %q", cfg.PayerKeypairPath, expectedPayerPath)
	}
	expectedRecipientPath := filepath.Join(workspaceDir, "keys", "receiver_id.json")
	if cfg.RecipientKeypairPath != expectedRecipientPath {
		t.Fatalf("unexpected recipient keypair path: got %q", cfg.RecipientKeypairPath)
	}
	if cfg.WsURL != "wss://api.devnet.solana.com" {
		t.Fatalf("unexpected websocket URL: got %q", cfg.WsURL)
	}
}

func TestWebsocketURLFromRPCURL(t *testing.T) {
	tests := []struct {
		name   string
		rpcURL string
		want   string
	}{
		{
			name:   "https",
			rpcURL: "https://api.devnet.solana.com",
			want:   "wss://api.devnet.solana.com",
		},
		{
			name:   "http",
			rpcURL: "http://localhost:8899",
			want:   "ws://localhost:8900",
		},
		{
			name:   "keeps path",
			rpcURL: "https://example.com/solana/rpc",
			want:   "wss://example.com/solana/rpc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := websocketURLFromRPCURL(tt.rpcURL)
			if err != nil {
				t.Fatalf("websocketURLFromRPCURL() returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("websocketURLFromRPCURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWebsocketURLFromRPCURLRejectsUnsupportedScheme(t *testing.T) {
	if _, err := websocketURLFromRPCURL("ftp://example.com"); err == nil {
		t.Fatal("expected unsupported scheme error")
	}
}

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()

	oldValues := make(map[string]string, len(keys))
	wasSet := make(map[string]bool, len(keys))
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		oldValues[key] = value
		wasSet[key] = ok
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for _, key := range keys {
			if wasSet[key] {
				_ = os.Setenv(key, oldValues[key])
			} else {
				_ = os.Unsetenv(key)
			}
		}
	})
}
