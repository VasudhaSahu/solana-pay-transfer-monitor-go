package fee

import "time"

// PriorityLevel represents a fee priority tier.
type PriorityLevel string

const (
    PriorityMin       PriorityLevel = "min"
    PriorityLow       PriorityLevel = "low"
    PriorityMedium    PriorityLevel = "medium"
    PriorityHigh      PriorityLevel = "high"
    PriorityVeryHigh  PriorityLevel = "very-high"
    PriorityUnsafeMax PriorityLevel = "unsafe-max"
)

// BaseFeePerSignature is the lamports fee per signature.
const BaseFeePerSignature uint64 = 5000

// MicroLamportsPerLamport is conversion factor: 1 lamport = 1,000,000 micro-lamports.
const MicroLamportsPerLamport uint64 = 1_000_000

// PriorityFeeEstimate holds fee information for a single priority level.
type PriorityFeeEstimate struct {
    Level              PriorityLevel `json:"level"`
    Description        string        `json:"description"`
    MicroLamportsPerCU uint64        `json:"microLamportsPerCU"`
    PriorityFeeLamports uint64       `json:"priorityFeeLamports"`
    TotalFeeLamports    uint64       `json:"totalFeeLamports"`
    PriorityFeeSOL      float64      `json:"priorityFeeSOL"`
    TotalFeeSOL         float64      `json:"totalFeeSOL"`
    Percentile          int          `json:"percentile"`
}

// FeeEstimateResult aggregates all priority levels and metadata.
type FeeEstimateResult struct {
    Min       *PriorityFeeEstimate              `json:"min"`
    Low       *PriorityFeeEstimate              `json:"low"`
    Medium    *PriorityFeeEstimate              `json:"medium"`
    High      *PriorityFeeEstimate              `json:"high"`
    VeryHigh  *PriorityFeeEstimate              `json:"veryHigh"`
    UnsafeMax *PriorityFeeEstimate              `json:"unsafeMax"`
    AllLevels []*PriorityFeeEstimate            `json:"allLevels"`

    ComputeUnits  uint64        `json:"computeUnits"`
    NumSignatures uint64        `json:"numSignatures"`
    BaseFee       uint64        `json:"baseFee"`
    SampledSlots  int           `json:"sampledSlots"`
    Timestamp     time.Time     `json:"timestamp"`
    RecommendedLevel PriorityLevel `json:"recommendedLevel"`
}
