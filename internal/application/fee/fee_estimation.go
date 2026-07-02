package fee

import (
	"context"
	"sort"

	dom "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/domain/fee"
	infra "github.com/VasudhaSahu/solana-pay-transfer-monitor-go/internal/infrastructure/solana"
)

// Service orchestrates fee estimation using the infrastructure client and domain rules.
type Service struct {
	client *infra.RPCClient
}

// NewFeeEstimationService creates a new Service.
func NewFeeEstimationService(client *infra.RPCClient) *Service {
	return &Service{client: client}
}

// EstimateForComputeUnits estimates fees for a given compute unit budget and signature count.
func (s *Service) EstimateForComputeUnits(ctx context.Context, computeUnits, numSignatures uint64) (*dom.FeeEstimateResult, error) {
	fees, err := s.client.GetPriorityFees(ctx)
	if err != nil {
		return nil, err
	}

	sort.Slice(fees, func(i, j int) bool { return fees[i] < fees[j] })

	percentiles := dom.CalculatePercentiles(fees)
	// SampledSlots is synthetic here; in a real implementation we'd derive it from RPC.
	return dom.BuildFeeEstimateResult(percentiles, computeUnits, numSignatures, len(fees)), nil
}

// DemoFeeEstimation runs a small demo estimation.
func DemoFeeEstimation(ctx context.Context, svc *Service) error {
	const computeUnits = 200_000
	const numSignatures = 1

	result, err := svc.EstimateForComputeUnits(ctx, computeUnits, numSignatures)
	if err != nil {
		return err
	}

	result.PrintAll()
	return nil
}
