package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for the demo.
type Config struct {
	Network              string // "devnet" or "local"
	RpcURL               string // e.g. https://api.devnet.solana.com or http://localhost:8899
	WsURL                string // e.g. wss://api.devnet.solana.com or ws://localhost:8900
	PayerKeypairPath     string // path to JSON keypair file for the sender
	RecipientKeypairPath string // path to JSON keypair file for the recipient (optional)
}

// Load loads configuration from environment variables or .env.
//
// Supported variables:
//
//	SOLANA_NETWORK          - "devnet" (default) or "local"
//	SOLANA_RPC_URL          - RPC endpoint (defaults to Devnet URL)
//	SOLANA_WS_URL           - WebSocket endpoint (defaults from SOLANA_RPC_URL)
//	SOLANA_PAYER_KEYPAIR    - path to sender keypair JSON file
//	SOLANA_RECIPIENT_KEYPAIR - path to recipient keypair JSON file
func Load() (Config, error) {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	envFile := findEnvFile(cwd)
	if envFile != "" {
		_ = godotenv.Load(envFile)
	}

	cfgDir := filepath.Dir(envFile)
	if cfgDir == "." {
		cfgDir = cwd
	}

	payerKeypairPath := os.Getenv("SOLANA_PAYER_KEYPAIR")
	if payerKeypairPath == "" {
		payerKeypairPath = os.Getenv("SOLANA_DEVNET_ID_KEYPAIR")
	}
	if payerKeypairPath != "" && !filepath.IsAbs(payerKeypairPath) {
		payerKeypairPath = filepath.Clean(filepath.Join(cfgDir, payerKeypairPath))
	}

	recipientKeypairPath := os.Getenv("SOLANA_RECIPIENT_KEYPAIR")
	if recipientKeypairPath != "" && !filepath.IsAbs(recipientKeypairPath) {
		recipientKeypairPath = filepath.Clean(filepath.Join(cfgDir, recipientKeypairPath))
	}
	cfg := Config{
		Network:              os.Getenv("SOLANA_NETWORK"),
		RpcURL:               os.Getenv("SOLANA_RPC_URL"),
		WsURL:                os.Getenv("SOLANA_WS_URL"),
		PayerKeypairPath:     payerKeypairPath,
		RecipientKeypairPath: recipientKeypairPath,
	}

	if cfg.Network == "" {
		cfg.Network = "devnet"
	}
	if cfg.RpcURL == "" {
		// Default to public Devnet node; can be overridden to point at a local validator.
		cfg.RpcURL = "https://api.devnet.solana.com"
	}
	if cfg.WsURL == "" {
		cfg.WsURL, err = websocketURLFromRPCURL(cfg.RpcURL)
		if err != nil {
			return Config{}, err
		}
	}
	if cfg.PayerKeypairPath == "" {
		return Config{}, fmt.Errorf("SOLANA_PAYER_KEYPAIR is required")
	}
	if cfg.RecipientKeypairPath == "" {
		return Config{}, fmt.Errorf("SOLANA_RECIPIENT_KEYPAIR is required")
	}

	return cfg, nil
}

func websocketURLFromRPCURL(rpcURL string) (string, error) {
	parsed, err := url.Parse(rpcURL)
	if err != nil {
		return "", fmt.Errorf("invalid SOLANA_RPC_URL %q: %w", rpcURL, err)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("invalid SOLANA_RPC_URL %q: missing host", rpcURL)
	}

	switch strings.ToLower(parsed.Scheme) {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	default:
		return "", fmt.Errorf("invalid SOLANA_RPC_URL %q: unsupported scheme %q", rpcURL, parsed.Scheme)
	}
	if parsed.Port() == "8899" {
		parsed.Host = net.JoinHostPort(parsed.Hostname(), "8900")
	}

	return parsed.String(), nil
}

func findEnvFile(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}

	for {
		candidate := filepath.Join(dir, ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}
