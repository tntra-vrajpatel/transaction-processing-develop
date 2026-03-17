package database_tests_TEMP

import "errors"

var (
    // PAN errors
    ErrInvalidPAN         = errors.New("invalid PAN number")
    ErrContainsWhitespace = errors.New("input contains whitespace")
    ErrInvalidCharacters  = errors.New("input contains non-digit characters")

    // Amount errors
    ErrInvalidAmount         = errors.New("invalid amount format")
    ErrAmountNegativeOrZero  = errors.New("amount must be greater than zero")
    ErrAmountExceedsMax      = errors.New("amount exceeds maximum allowed value")
    ErrAmountPrecision       = errors.New("amount has more than 2 decimal places")

    // Sanitization errors
    ErrInputTooLong         = errors.New("input exceeds maximum allowed length")
    ErrInputContainsControl = errors.New("input contains invalid control characters")
    ErrInputEmpty           = errors.New("input must not be empty")
)
