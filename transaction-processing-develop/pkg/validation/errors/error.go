package errors

import (
	"errors"
	"fmt"
)

//
// ==========================
// Error Category Definition
// ==========================
//

type Category string

const (
	CategoryValidation Category = "VALIDATION"
	CategoryBusiness   Category = "BUSINESS"
	CategoryDatabase   Category = "DATABASE"
	CategoryInternal   Category = "INTERNAL"
)

//
// ==========================
// Error Code Definition
// ==========================
//

// Use namespaced codes for scalability
const (
	// Validation Errors
	CodeInvalidPAN       = "VAL_INVALID_PAN"
	CodeInvalidAmount    = "VAL_INVALID_AMOUNT"
	CodeRequiredField    = "VAL_REQUIRED_FIELD"
	CodeInvalidFormat    = "VAL_INVALID_FORMAT"

	// Database Errors
	CodeDBConnection     = "DB_CONNECTION_FAILED"
	CodeDBTransaction    = "DB_TRANSACTION_FAILED"

	// Internal Errors
	CodeInternal         = "INT_INTERNAL_ERROR"
)

//
// ==========================
// PlatformError Structure
// ==========================
//

type PlatformError struct {
	Code     string
	Message  string
	Category Category
	Field    string                 // Optional (used mainly for validation errors)
	Metadata map[string]interface{} // Optional additional details
	Err      error                  // Wrapped underlying error (not exposed in JSON)
}

//
// ==========================
// Implement error interface
// ==========================
//

func (e *PlatformError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

//
// ==========================
// Unwrap support (Go error chaining)
// ==========================
//

func (e *PlatformError) Unwrap() error {
	return e.Err
}

//
// ==========================
// Factory Functions
// ==========================
//

// Generic constructor
func New(
	category Category,
	code string,
	message string,
	field string,
	metadata map[string]interface{},
	err error,
) *PlatformError {
	return &PlatformError{
		Code:     code,
		Message:  message,
		Category: category,
		Field:    field,
		Metadata: metadata,
		Err:      err,
	}
}

// Validation error helper
func NewValidationError(code, message, field string) *PlatformError {
	return New(CategoryValidation, code, message, field, nil, nil)
}

// Database error helper
func NewDatabaseError(code, message string, err error) *PlatformError {
	return New(CategoryDatabase, code, message, "", nil, err)
}

// Internal error helper
func NewInternalError(message string, err error) *PlatformError {
	return New(CategoryInternal, CodeInternal, message, "", nil, err)
}

//
// ==========================
// Utility Helpers
// ==========================
//

// IsCategory checks if error belongs to a specific category
func IsCategory(err error, category Category) bool {
	var pe *PlatformError
	if errors.As(err, &pe) {
		return pe.Category == category
	}
	return false
}

// IsCode checks if error has a specific code
func IsCode(err error, code string) bool {
	var pe *PlatformError
	if errors.As(err, &pe) {
		return pe.Code == code
	}
	return false
}