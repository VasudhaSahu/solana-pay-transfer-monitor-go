# Architecture

## Overview

`solana-pay-transfer-monitor-go` is a small Go demo that combines:

- A Solana Pay-style payment flow from a sender to a recipient, with on-chain reference tagging and confirmation.
- A priority fee estimation service that derives fee tiers from recent prioritization fee data.
- Multiple account monitoring modes to demonstrate polling, WebSocket, signature confirmation, and hybrid strategies.

The project is intentionally focused: a single RPC backend (Solana Devnet or a local node), one CLI entrypoint, and a layered design.

## Layers

- **Interfaces (CLI)**  
  `cmd/demo/main.go` wires configuration, infrastructure, and application services and runs small demos (fee estimation, payment, and monitoring).

- **Application / Use Cases**  
  - `internal/application/fee/usecase.go` contains fee estimation service logic. It depends only on a thin RPC client and domain rules.  
  - `internal/application/payment/payment.go` implements `PaymentService` for a Solana Pay-style payment flow and URL generation.  
  - `internal/application/payment/monitoring_demo.go` provides monitoring helpers for polling, WebSocket subscription, WebSocket signature confirmation, and hybrid monitoring.

- **Domain**  
  - `internal/domain/fee/*` defines fee entities (`FeeEstimateResult`, `PriorityFeeEstimate`, `PriorityLevel`) and fee rules (percentiles, lamport/SOL conversions, textual descriptions).  

- **Infrastructure**  
  - `internal/infrastructure/solana/client.go` implements a thin RPC client using `solana-go/rpc`. It knows how to call Solana APIs but does not contain business logic.  
  - `internal/infrastructure/solana/keyloader.go` handles keypair loading and public key parsing.

- **Configuration**  
  `internal/config/config.go` loads environment variables such as `SOLANA_NETWORK`, `SOLANA_RPC_URL`, `SOLANA_PAYER_KEYPAIR`, and `SOLANA_RECIPIENT_KEYPAIR`. The entrypoint uses this configuration to construct clients and services.

## Request Flow (Payment Demo)

1. Configuration is loaded (network, RPC URL, sender keypair path, recipient public key).
2. The CLI entrypoint constructs an RPC client and payment service.
3. A `PaymentRequest` is created with amount, label, message, memo, and a randomly generated reference key.
4. A Solana Pay-style URL is generated for the request.
5. The payment service builds and signs a transfer transaction on Devnet or a local node.
6. The transaction is tagged with the reference key as a readonly account and sent.
7. The service polls the blockchain for signatures involving the reference key and confirms the payment when found.

## Fee Estimation Flow

1. The fee service requests recent prioritization fees via the RPC client (synthetic data in this demo).  
2. Fees are sorted and percentiles (min/25th/50th/75th/95th/max) are calculated.  
3. Domain rules build `PriorityFeeEstimate` objects for each tier, including lamport and SOL amounts.  
4. A `FeeEstimateResult` is returned, which can be printed as a table or serialized to JSON.

## Local Node vs Devnet

The demo can run against:

- **Devnet** (default): using `SOLANA_RPC_URL=https://api.devnet.solana.com`.  
- **Local node**: set `SOLANA_RPC_URL` to your local validator endpoint (e.g., `http://localhost:8899`).

The rest of the code is agnostic to the network; switching between Devnet and a local validator is done entirely via configuration.

## Limitations

This project is deliberately small and does not attempt to be production-ready. Potential extensions include:

- Integrating real prioritization fee RPCs instead of synthetic data.
- Adding structured logging and metrics.
- Exposing the fee estimation and payment flows via an HTTP API with Swagger documentation.
- Adding tests around fee rules and payment flows.
