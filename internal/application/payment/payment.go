package payment

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	infra "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/infrastructure/solana"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

type PaymentService struct {
	client *infra.RPCClient
}

func NewPaymentService(client *infra.RPCClient) *PaymentService {
	return &PaymentService{
		client: client,
	}
}

func (ps *PaymentService) PaymentFlow(ctx context.Context, sender solana.PrivateKey, recipient solana.PublicKey, amountSol string) error {
	// Implementation for payment flow
	amount := amountSol       // Amount to transfer in SOL
	label := "Demo Store"     // Merchant label
	message := "Order #12345" // Description visible to customer
	memo := "DemoMemo"        // Optional memo text

	// 1. Generate Solana Pay URL including unique payment reference
	paymentURL, reference := GenerateSolanaPayURL(recipient, amount, label, message, memo)
	fmt.Println("\n\nGenerated Solana Pay URL:", paymentURL)
	fmt.Println("\nPayment Reference PubKey:", reference.String())

	// 1.5. Verify recipient account exists, if not, initialize it with airdrop
	fmt.Println("\nVerifying recipient account exists...")
	recipientInfo, err := ps.client.GetAccountInfo(ctx, recipient)
	if err != nil {
		fmt.Println("Recipient account not found (error during check). Initializing with airdrop...")
	} else if recipientInfo == nil {
		fmt.Println("Recipient account not found. Initializing with airdrop...")
	}

	// If recipient account does not exist, request an airdrop to create it
	if err != nil || recipientInfo == nil {
		fmt.Println("Sending airdrop to recipient...")
		_, err := ps.client.RequestAirdrop(ctx, recipient, 0.5*1e9) // Airdrop 0.5 SOL
		if err != nil {
			return fmt.Errorf("failed to airdrop to recipient: %w", err)
		}
		fmt.Println("Airdrop sent to recipient. Waiting for confirmation...")
		time.Sleep(3 * time.Second) // Wait for airdrop to be processed
	} else {
		fmt.Println("Recipient account exists with balance:", recipientInfo.Lamports/1e9, "SOL")
	}

	// 2. Get latest blockhash for transaction
	recent, err := ps.client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		panic(err)
	}
	fmt.Println("\nLatest Blockhash:", recent.String())

	// 3. Create a transfer instruction to move lamports from sender to recipient
	//    Also attach the reference public key as a readonly account, tagging the payment on-chain
	instruction := system.NewTransferInstruction(
		uint64(0.01*1e9), // Convert 0.01 SOL to lamports (1 SOL = 1e9 lamports)
		sender.PublicKey(),
		recipient,
	).Build()

	// 4. Build a new transaction with the transfer instruction
	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		recent,
		solana.TransactionPayer(sender.PublicKey()),
	)
	if err != nil {
		log.Fatalf("Failed to build transaction: %v", err)
	}

	// 5. Append the unique payment reference public key to the transaction's Message AccountKeys
	// This adds the reference key into transaction metadata (readonly account)
	tx.Message.AccountKeys = append(tx.Message.AccountKeys, reference)

	// 6. Sign the transaction with the sender's private key
	// Note: In a real app, this signing is done by the customer wallet, here simulated in backend
	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if sender.PublicKey().Equals(key) {
			return &sender
		}
		return nil
	})
	if err != nil {
		log.Fatalf("Failed to sign transaction: %v", err)
	}

	// 7. Send the signed transaction to Solana network
	txSignature, err := ps.client.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{
		SkipPreflight:       false,
		PreflightCommitment: rpc.CommitmentFinalized,
	})
	if err != nil {
		log.Fatalf("Failed to send transaction: %v", err)
	}

	fmt.Println("\nTransaction sent! Signature:", txSignature.String())

	// 8. Poll the Solana network to confirm the transaction by searching for the reference
	fmt.Println("\nWaiting for transaction confirmation with reference...")

	for {
		signatures, err := ps.client.GetSignaturesForAddress(ctx, reference)
		if err != nil {
			log.Printf("Error fetching signatures for reference: %v", err)
		}

		// Confirm transaction found with expected signature
		if len(signatures) > 0 && signatures[0].Signature.String() == txSignature.String() {
			fmt.Println("\nPayment validated! Reference transaction confirmed:", signatures[0].Signature)
			break
		}

		time.Sleep(2 * time.Second)
	}

	// 9. Transaction confirmed, proceed with post-payment processing like order fulfillment
	fmt.Println("\nOrder completed successfully.")

	return nil
}

// GenerateSolanaPayURL generates a Solana Pay URL that a customer can use to pay.
// It builds a URL with recipient, amount (in SOL), and other metadata including a unique "reference" public key.
// The reference is used to tag payment transactions on-chain for backend validation.
func GenerateSolanaPayURL(
	recipient solana.PublicKey, // Merchant receiving wallet public key
	amount string, // Payment amount in SOL ("0.01", "20.0")
	label string, // Merchant label (e.g., "Demo Store")
	message string, // Description/message for the customer (e.g., "Order #1234")
	memo string, // Optional memo field (e.g., "memo info")
) (string, solana.PublicKey) {

	// Generate a new unique Solana public key to serve as the "payment reference"
	// This key tags the payment on-chain and ties it to a specific order/invoice
	reference := solana.NewWallet().PublicKey()

	// Base of the Solana Pay URL including recipient address
	base := fmt.Sprintf("\nsolana:%s", recipient.String())

	// URL query parameters as per Solana Pay spec
	params := url.Values{}
	params.Add("amount", amount)                // Amount to pay
	params.Add("reference", reference.String()) // Unique payment reference public key
	params.Add("label", label)                  // Merchant label shown in wallets
	params.Add("message", message)              // Description message
	params.Add("memo", memo)                    // Optional memo field

	// Final Solana Pay payment request URL
	paymentURL := fmt.Sprintf("%s?%s", base, params.Encode())

	return paymentURL, reference // Return URL and reference for backend use
}
