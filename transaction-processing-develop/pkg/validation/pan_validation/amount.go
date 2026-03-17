package validation

import (
    "math"
    "strconv"
    "strings"
)

const MaxTransactionAmount = 1_000_000.00

func ValidateAmount(amount string) error {

    if strings.ContainsAny(amount, " \t\n\r") {
        return ErrContainsWhitespace
    }

    if amount == "" {
        return ErrInvalidAmount
    }

    val, err := strconv.ParseFloat(amount, 64)
    if err != nil {
        return ErrInvalidAmount
    }
    
    if val <= 0 {
        return ErrAmountNegativeOrZero
    }

    if val > MaxTransactionAmount {
        return ErrAmountExceedsMax
    }

    rounded := math.Round(val*100) / 100
    if math.Abs(val-rounded) > 1e-9 {
        return ErrAmountPrecision
    }

    return nil
}
