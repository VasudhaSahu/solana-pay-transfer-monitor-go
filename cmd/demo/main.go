package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc/ws"

	appfee "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/application/fee"
	apppay "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/application/payment"
	cfg "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/config"
	infra "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/infrastructure/solana"
)

func main() {
	ctx := context.Background()

	// Load configuration from environment / .env
	config, err := cfg.Load()
	if err != nil {
		log.Fatalf("config load error: %v", err)
	}

	fmt.Println("Solana Pay Transfer Monitor Demo")
	fmt.Printf("Network: %s, RPC: %s, WebSocket: %s\n", config.Network, config.RpcURL, config.WsURL)

	// Build convenience wrapper RPC client for HTTP RPC calls
	rpcClient := infra.NewRPCClient(config.RpcURL)

	// Load sender / customer keypair (from JSON keypair file)
	senderPriv, err := infra.LoadPrivateKeyFromFile(config.PayerKeypairPath)
	if err != nil {
		log.Fatalf("failed to load sender keypair: %v", err)
	}
	sender := solana.PrivateKey(senderPriv)
	fmt.Println("sender (customer) pubkey:", sender.PublicKey().String())

	// Options:
	// 1. Read recipient / merchant keypair from config (JSON keypair file)
	// 2. Parse recipient / merchant public key from config
	// 3. Create a recipient
	//		recipient := solana.NewWallet()
	// 		fmt.Println("Recipient Address:", recipient.PublicKey().String())
	recipientPriv, err := infra.LoadPrivateKeyFromFile(config.RecipientKeypairPath)
	if err != nil {
		log.Fatalf("failed to load recipient keypair: %v", err)
	}
	fmt.Println("Recipient (merchant) pubkey:", recipientPriv.PublicKey().String())

	// Build services
	feeSvc := appfee.NewFeeEstimationService(rpcClient)
	paymentSvc := apppay.NewPaymentService(rpcClient)

	// Simple CLI menu
	for {
		fmt.Println()
		fmt.Println("Select demo mode:")
		fmt.Println("1 - Priority fee estimation")
		fmt.Println("2 - Payment flow (transfer + reference monitoring)")
		fmt.Println("3 - Monitoring - polling")
		fmt.Println("4 - Monitoring - WebSocket account subscription")
		fmt.Println("5 - Monitoring - hybrid (WebSocket + polling)")
		fmt.Println("6 - Monitoring - WebSocket + signature confirmation")
		fmt.Println("0 - Exit")
		fmt.Print("Enter option: ")

		var choice int
		if _, err := fmt.Scan(&choice); err != nil {
			log.Printf("input error: %v", err)
			continue
		}

		switch choice {
		case 0:
			fmt.Println("Exiting demo.")
			return
		case 1:
			if err := appfee.DemoFeeEstimation(ctx, feeSvc); err != nil {
				log.Printf("fee demo error: %v", err)
			}
		case 2:
			if err := paymentSvc.PaymentFlow(ctx, sender, recipientPriv.PublicKey(), "0.01"); err != nil {
				log.Printf("payment demo error: %v", err)
			}
		case 3:
			apppay.MonitorPolling(ctx, rpcClient, sender.PublicKey().String())
		case 4:
			wsClient, err := connectWebSocket(ctx, config.WsURL)
			if err != nil {
				log.Printf("websocket connect error: %v", err)
				continue
			}
			apppay.MonitorWebSocket(ctx, wsClient, sender.PublicKey().String())
			wsClient.Close()
		case 5:
			fmt.Println("Starting hybrid monitoring (WebSocket + polling)...")
			wsClient, err := connectWebSocket(ctx, config.WsURL)
			if err != nil {
				log.Printf("websocket connect error: %v", err)
				continue
			}
			apppay.MonitorHybrid(ctx, rpcClient, wsClient, sender.PublicKey().String())
			wsClient.Close()
		case 6:
			fmt.Print("Enter transaction signature to confirm: ")
			var txSignature string
			if _, err := fmt.Scan(&txSignature); err != nil {
				log.Printf("input error: %v", err)
				continue
			}
			wsClient, err := connectWebSocket(ctx, config.WsURL)
			if err != nil {
				log.Printf("websocket connect error: %v", err)
				continue
			}
			apppay.MonitorWebSocketWithSignature(ctx, wsClient, sender.PublicKey().String(), txSignature)
			wsClient.Close()
		default:
			fmt.Println("Unknown option")
		}
	}
}

func connectWebSocket(ctx context.Context, wsURL string) (*ws.Client, error) {
	client, err := ws.Connect(ctx, wsURL)
	if err != nil {
		return nil, fmt.Errorf("new ws client for %s failed at local time %s: %w", wsURL, time.Now().Format(time.RFC3339), err)
	}
	return client, nil
}
