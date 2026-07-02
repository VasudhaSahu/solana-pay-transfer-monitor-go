package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"

	infra "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/infrastructure/solana"
)

// -------------------------------------------------------------------------------------
//  1. MonitorWebSocket listens to real-time account changes via WebSocket subscription.
//     real-time wallet/account state listener
//
// -------------------------------------------------------------------------------------
func MonitorWebSocket(ctx context.Context, wsClient *ws.Client, pubKeyStr string) {
	pubKey := solana.MustPublicKeyFromBase58(pubKeyStr)

	sub, err := wsClient.AccountSubscribe(pubKey, "")
	if err != nil {
		panic(err)
	}
	fmt.Println("Listening to real-time account changes via WebSocket...")

	for {
		msg, err := sub.Recv(ctx)
		if err != nil {
			fmt.Println("WebSocket error:", err)
			break
		}
		fmt.Println("New account update event:")
		fmt.Printf("Lamports: %v\n", msg.Value.Lamports)
		fmt.Printf("Owner: %v\n", msg.Value.Owner.String())
	}
}

// ------------------------------------------------------------------------------------------
//  2. WebSocket with Transaction Signature Confirmation
//     transaction confirmation watcher plus account update listener
//
// --------------------------------------------------------------------------------------------
func MonitorWebSocketWithSignature(ctx context.Context, wsClient *ws.Client, pubKeyStr, txSignatureStr string) {

	pubKey := solana.MustPublicKeyFromBase58(pubKeyStr)
	sub, err := wsClient.AccountSubscribe(pubKey, "")
	if err != nil {
		panic(err)
	}
	fmt.Println("Listening to real-time account changes via WebSocket...")

	// Launch goroutine for listening to account changes
	go func() {
		for {
			msg, err := sub.Recv(ctx)
			if err != nil {
				fmt.Println("WebSocket error:", err)
				break
			}
			fmt.Println("New account update event:")
			fmt.Printf("Lamports: %v\n", msg.Value.Lamports)
			fmt.Printf("Owner: %v\n", msg.Value.Owner.String())
		}
	}()

	// Now, listen for confirmation of a specific transaction signature
	txSig := solana.MustSignatureFromBase58(txSignatureStr)
	sigSub, err := wsClient.SignatureSubscribe(txSig, rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Waiting for confirmation of transaction signature: %s\n", txSignatureStr)

	confirmation, err := sigSub.Recv(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println("Transaction Confirmation Received:")
	fmt.Printf("Slot: %d\n", confirmation.Context.Slot)

	if confirmation.Value.Err != nil {
		fmt.Printf("Transaction failed with error: %v\n", confirmation.Value.Err)
	} else {
		fmt.Println("Transaction confirmed successfully with no errors!")
	}

}

// ------------------------------------------------------------------------------------------
//  3. Polling-based Monitoring
//     polls RPC for new signatures and balance changes.
//     fallback approach
//
// ------------------------------------------------------------------------------------------
func MonitorPolling(ctx context.Context, client *infra.RPCClient, pubKeyStr string) {
	var lastSignature string
	var lastBalance uint64
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			{
				pubKey := solana.MustPublicKeyFromBase58(pubKeyStr)

				fmt.Println("Polling Solana RPC for new transactions...")

				txns, err := client.GetSignaturesForAddress(ctx, pubKey)
				if err != nil {
					fmt.Println("Error fetching signatures:", err)
					time.Sleep(10 * time.Second)
					continue
				}

				if len(txns) > 0 && txns[0].Signature.String() != lastSignature {
					fmt.Printf("Detected new transaction: %s\n", txns[0].Signature.String())
					lastSignature = txns[0].Signature.String()

					// Optionally fetch full transaction details here
					tx, err := client.GetTransaction(ctx, txns[0].Signature, &rpc.GetTransactionOpts{
						Commitment: rpc.CommitmentFinalized,
						Encoding:   solana.EncodingBase64,
					})
					if err != nil {
						fmt.Println("Error fetching transaction details:", err)
					} else if tx != nil {
						fmt.Println("Transaction fetched and can be processed here")
						// decode and analyze the transaction if required, e.g., check for specific instructions, references, etc.
					}
				}

				balanceResp, err := client.GetBalance(ctx, pubKey, rpc.CommitmentFinalized)
				if err != nil {
					fmt.Println("Error fetching balance:", err)
				} else {
					if balanceResp.Value != lastBalance {
						fmt.Printf("Balance changed: %d lamports (%.9f SOL)\n", balanceResp.Value, float64(balanceResp.Value)/1e9)
						lastBalance = balanceResp.Value
					}

				}

			}
		}
	}

}

// ------------------------------------------------------------------------------------------
// 4. Hybrid (WebSocket + Polling Failover)
// ------------------------------------------------------------------------------------------
func MonitorHybrid(ctx context.Context, client *infra.RPCClient, wsClient *ws.Client, pubKeyStr string) {
	pubKey := solana.MustPublicKeyFromBase58(pubKeyStr)

	sub, err := wsClient.AccountSubscribe(pubKey, "")
	if err != nil {
		panic(err)
	}
	fmt.Println("Hybrid monitoring started (WebSocket + Polling backup)...")

	// Polling backup
	go func(ctx context.Context) {
		lastSignature := ""
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				{
					txns, err := client.GetSignaturesForAddress(ctx, pubKey)
					if err != nil {
						fmt.Println("Polling error:", err)
						continue
					}

					if len(txns) > 0 && txns[0].Signature.String() != lastSignature {
						fmt.Printf("New transaction (backup polling): %s\n", txns[0].Signature.String())
						lastSignature = txns[0].Signature.String()
					}
				}
			}
		}
	}(ctx)

	// WebSocket listener
	for {
		msg, err := sub.Recv(ctx)
		if err != nil {
			fmt.Println("WebSocket disconnected:", err)
			break
		}
		fmt.Println("Real-time WebSocket update:")
		fmt.Printf("Lamports: %v\n", msg.Value.Lamports)
		fmt.Printf("Owner: %v\n", msg.Value.Owner.String())
	}
}
