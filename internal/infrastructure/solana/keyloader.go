package solana

import (
    "fmt"

    "github.com/gagliardetto/solana-go"
)

// LoadPrivateKeyFromFile loads a private key from a JSON keypair file produced by solana-keygen.
// The path is provided via configuration; the actual file is never committed to this repo.
func LoadPrivateKeyFromFile(path string) (solana.PrivateKey, error) {
    priv, err := solana.PrivateKeyFromSolanaKeygenFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to load keypair from %s: %w", path, err)
    }
    return priv, nil
}

// ParsePublicKey parses a base58-encoded public key string.
func ParsePublicKey(base58 string) (solana.PublicKey, error) {
    pub, err := solana.PublicKeyFromBase58(base58)
    if err != nil {
        return solana.PublicKey{}, fmt.Errorf("invalid public key %q: %w", base58, err)
    }
    return pub, nil
}
