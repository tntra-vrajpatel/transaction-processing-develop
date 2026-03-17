package validation

import (
	"testing"
)

func TestValidateAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount   string
		wantErr error
	}{
		{
			name:    "Valid integer amount",
			amount:   "100",
			wantErr: nil,
		},
		{
			name:    "Valid decimal amount",
			amount:   "999.99",
			wantErr: nil,
		},
		{
			name:    "Valid max amount",
			amount:   "1000000.00",
			wantErr: nil,
		},
		{
			name:    "Empty string",
			amount:   "",
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "Contains whitespace",
			amount:   "100 ",
			wantErr: ErrContainsWhitespace,
		},
		{
			name:    "Contains tab",
			amount:   "\t100",
			wantErr: ErrContainsWhitespace,
		},
		{
			name:    "Invalid numeric format",
			amount:   "abc",
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "Negative amount",
			amount:   "-10",
			wantErr: ErrAmountNegativeOrZero,
		},
		{
			name:    "Zero amount",
			amount:   "0",
			wantErr: ErrAmountNegativeOrZero,
		},
		{
			name:    "Exceeds max amount",
			amount:   "1000000.01",
			wantErr: ErrAmountExceedsMax,
		},
		{
			name:    "More than two decimal places",
			amount:   "10.123",
			wantErr: ErrAmountPrecision,
		},
		{
			name:    "Very small precision violation",
			amount:   "0.001",
			wantErr: ErrAmountPrecision,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAmount(tt.amount)

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if tt.wantErr != nil && err != tt.wantErr {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}