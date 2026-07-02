package fee

import (
    "encoding/json"
    "fmt"
    "time"
)

// PercentileValues holds raw percentile values in micro-lamports per CU.
type PercentileValues struct {
    Min      uint64
    Low      uint64
    Medium   uint64
    High     uint64
    VeryHigh uint64
    Max      uint64
}

// CalculatePercentiles calculates all required percentiles from sorted fee values.
func CalculatePercentiles(sortedFees []uint64) *PercentileValues {
    if len(sortedFees) == 0 {
        // Return default values if no data.
        return &PercentileValues{
            Min:      0,
            Low:      1000,
            Medium:   10000,
            High:     50000,
            VeryHigh: 100000,
            Max:      500000,
        }
    }

    n := len(sortedFees)

    return &PercentileValues{
        Min:      sortedFees[0],
        Low:      percentile(sortedFees, 25),
        Medium:   percentile(sortedFees, 50),
        High:     percentile(sortedFees, 75),
        VeryHigh: percentile(sortedFees, 95),
        Max:      sortedFees[n-1],
    }
}

// percentile calculates the p-th percentile using linear interpolation.
func percentile(sortedValues []uint64, p int) uint64 {
    if len(sortedValues) == 0 {
        return 0
    }
    if len(sortedValues) == 1 {
        return sortedValues[0]
    }

    n := float64(len(sortedValues))
    index := (float64(p) / 100.0) * (n - 1)

    lower := int(index)
    upper := lower + 1

    if upper >= len(sortedValues) {
        return sortedValues[len(sortedValues)-1]
    }

    fraction := index - float64(lower)
    result := float64(sortedValues[lower]) + fraction*(float64(sortedValues[upper])-float64(sortedValues[lower]))

    return uint64(result)
}

// BuildFeeEstimateResult builds the complete fee estimate result.
func BuildFeeEstimateResult(
    percentiles *PercentileValues,
    computeUnits uint64,
    numSignatures uint64,
    sampledSlots int,
) *FeeEstimateResult {

    baseFee := BaseFeePerSignature * numSignatures

    min := buildPriorityFeeEstimate(
        PriorityMin,
        "Minimum observed - Best for non-urgent, cost-optimized transactions",
        percentiles.Min,
        computeUnits,
        baseFee,
        0,
    )

    low := buildPriorityFeeEstimate(
        PriorityLow,
        "25th percentile - Budget-friendly with reasonable confirmation",
        percentiles.Low,
        computeUnits,
        baseFee,
        25,
    )

    medium := buildPriorityFeeEstimate(
        PriorityMedium,
        "50th percentile (Recommended) - Median fee for reliable confirmation",
        percentiles.Medium,
        computeUnits,
        baseFee,
        50,
    )

    high := buildPriorityFeeEstimate(
        PriorityHigh,
        "75th percentile - Higher fees for faster processing",
        percentiles.High,
        computeUnits,
        baseFee,
        75,
    )

    veryHigh := buildPriorityFeeEstimate(
        PriorityVeryHigh,
        "95th percentile - Premium fees for maximum speed",
        percentiles.VeryHigh,
        computeUnits,
        baseFee,
        95,
    )

    unsafeMax := buildPriorityFeeEstimate(
        PriorityUnsafeMax,
        "Maximum observed - Emergency use only, often unnecessarily high",
        percentiles.Max,
        computeUnits,
        baseFee,
        100,
    )

    return &FeeEstimateResult{
        Min:       min,
        Low:       low,
        Medium:    medium,
        High:      high,
        VeryHigh:  veryHigh,
        UnsafeMax: unsafeMax,
        AllLevels: []*PriorityFeeEstimate{min, low, medium, high, veryHigh, unsafeMax},

        ComputeUnits:     computeUnits,
        NumSignatures:    numSignatures,
        BaseFee:          baseFee,
        SampledSlots:     sampledSlots,
        Timestamp:        time.Now().UTC(),
        RecommendedLevel: PriorityMedium,
    }
}

// buildPriorityFeeEstimate builds a single priority fee estimate.
func buildPriorityFeeEstimate(
    level PriorityLevel,
    description string,
    microLamportsPerCU uint64,
    computeUnits uint64,
    baseFee uint64,
    percentile int,
) *PriorityFeeEstimate {

    priorityFeeLamports := (microLamportsPerCU * computeUnits) / MicroLamportsPerLamport
    totalFeeLamports := baseFee + priorityFeeLamports

    return &PriorityFeeEstimate{
        Level:               level,
        Description:         description,
        MicroLamportsPerCU:  microLamportsPerCU,
        PriorityFeeLamports: priorityFeeLamports,
        TotalFeeLamports:    totalFeeLamports,
        PriorityFeeSOL:      float64(priorityFeeLamports) / 1e9,
        TotalFeeSOL:         float64(totalFeeLamports) / 1e9,
        Percentile:          percentile,
    }
}

// GetFeeByLevel returns the fee estimate for a specific priority level.
func (r *FeeEstimateResult) GetFeeByLevel(level PriorityLevel) *PriorityFeeEstimate {
    switch level {
    case PriorityMin:
        return r.Min
    case PriorityLow:
        return r.Low
    case PriorityMedium:
        return r.Medium
    case PriorityHigh:
        return r.High
    case PriorityVeryHigh:
        return r.VeryHigh
    case PriorityUnsafeMax:
        return r.UnsafeMax
    default:
        return r.Medium
    }
}

// ToJSON returns the result as JSON.
func (r *FeeEstimateResult) ToJSON() ([]byte, error) {
    return json.MarshalIndent(r, "", " ")
}

// PrintAll prints all fee estimates in a human-readable table.
func (r *FeeEstimateResult) PrintAll() {
    fmt.Println("============================================================")
    fmt.Printf("PRIORITY FEE ESTIMATES (Compute Units: %d, Signatures: %d)\n", r.ComputeUnits, r.NumSignatures)
    fmt.Printf("Base Fee: %d lamports | Sampled Slots: %d\n", r.BaseFee, r.SampledSlots)
    fmt.Println("============================================================")
    fmt.Println()
    fmt.Printf("%-10s | %14s | %40s | %40s\n", "Level", "µLamports/CU", "Priority Fee", "Total Fee")
    fmt.Println("------------------------------------------------------------")
    for _, level := range r.AllLevels {
        fmt.Printf("%-10s | %12d µL/CU | Priority: %10d lamports (%.9f SOL) | Total: %10d lamports (%.9f SOL)\n",
            level.Level,
            level.MicroLamportsPerCU,
            level.PriorityFeeLamports,
            level.PriorityFeeSOL,
            level.TotalFeeLamports,
            level.TotalFeeSOL,
        )
    }
    fmt.Println()
    fmt.Printf("Recommended: %s\n", r.RecommendedLevel)
    fmt.Println("============================================================")
}
