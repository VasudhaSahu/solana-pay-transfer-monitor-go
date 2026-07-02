package solana

import (
	"context"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// RPCClient is a thin wrapper around the solana-go RPC client.
type RPCClient struct {
	rpc *rpc.Client
}

// NewRPCClient creates a new RPC client for the given URL.
func NewRPCClient(rpcURL string) *RPCClient {
	return &RPCClient{rpc: rpc.New(rpcURL)}
}

// GetBalance returns the balance of the given public key with the specified commitment level.
func (c *RPCClient) GetBalance(ctx context.Context, publicKey solana.PublicKey, commitment rpc.CommitmentType) (out *rpc.GetBalanceResult, err error) {
	resp, err := c.rpc.GetBalance(ctx, publicKey, commitment)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetLatestBlockhash returns the latest finalized blockhash.
func (c *RPCClient) GetLatestBlockhash(ctx context.Context, commitment rpc.CommitmentType) (solana.Hash, error) {
	resp, err := c.rpc.GetLatestBlockhash(ctx, commitment)
	if err != nil {
		return solana.Hash{}, err
	}
	return resp.Value.Blockhash, nil
}

// SendTransaction sends a signed transaction and returns its signature.
func (c *RPCClient) SendTransaction(ctx context.Context, tx *solana.Transaction) (solana.Signature, error) {
	sig, err := c.rpc.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{
		SkipPreflight:       false,
		PreflightCommitment: rpc.CommitmentFinalized,
		MaxRetries:          nil,
	})
	return sig, err
}

// SendTransactionWithOpts sends a signed transaction with custom options and returns its signature.
func (c *RPCClient) SendTransactionWithOpts(ctx context.Context, tx *solana.Transaction, opts rpc.TransactionOpts) (solana.Signature, error) {
	sig, err := c.rpc.SendTransactionWithOpts(ctx, tx, opts)
	return sig, err
}

// GetTransaction retrieves a transaction by its signature.
func (c *RPCClient) GetTransaction(ctx context.Context, signature solana.Signature, opts *rpc.GetTransactionOpts) (*rpc.GetTransactionResult, error) {
	return c.rpc.GetTransaction(ctx, signature, opts)
}

// GetSignaturesForAddress returns signatures involving the given address.
// For solana-go v1.14.0 this returns []*rpc.TransactionSignature.
func (c *RPCClient) GetSignaturesForAddress(ctx context.Context, address solana.PublicKey) ([]*rpc.TransactionSignature, error) {
	return c.rpc.GetSignaturesForAddress(ctx, address)
}

// GetAccountInfo retrieves account information for the given public key.
func (c *RPCClient) GetAccountInfo(ctx context.Context, publicKey solana.PublicKey) (*rpc.Account, error) {
	resp, err := c.rpc.GetAccountInfo(ctx, publicKey)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	return resp.Value, nil
}

// RequestAirdrop requests an airdrop of lamports to the given public key (devnet/testnet only).
func (c *RPCClient) RequestAirdrop(ctx context.Context, publicKey solana.PublicKey, lamports uint64) (solana.Signature, error) {
	return c.rpc.RequestAirdrop(ctx, publicKey, lamports, rpc.CommitmentFinalized)
}

// GetPriorityFees is a placeholder that would call recent prioritization fee RPCs.
// In a real implementation, this would query getRecentPrioritizationFees or similar.
func (c *RPCClient) GetPriorityFees(ctx context.Context) ([]uint64, error) {
	// For demo purposes, return a synthetic fee distribution.
	return []uint64{500, 800, 1000, 1500, 2000, 5000, 10000, 20000, 50000, 100000}, nil
}
