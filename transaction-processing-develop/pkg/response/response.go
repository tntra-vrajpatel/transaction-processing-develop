package response

import (
	"github.com/PayWithSpireInc/transaction-processing/pkg/validation/errors"
)

type Status string

const (
	StatusSuccess = "success"
	StatusError   = "error"
)

// ErrorResponse represents the structure of an error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Reporesents standard API Response format
type Envelop struct {
	Status        Status         `json:"status"`
	Data          interface{}    `json:"data,omitempty"`
	Error         *ErrorResponse `json:"error,omitempty"`
	CorrelationId string         `json:"correlation_id"`
}

func Success(data interface{}, correlationId string) Envelop {
	return Envelop{
		Status:        StatusSuccess,
		Data:          data,
		CorrelationId: correlationId,
	}
}

func Error(err error, correlationId string) Envelop {

	var apiError ErrorResponse

	if pe, ok := err.(*errors.PlatformError); ok {

		apiError = ErrorResponse{
			Code:    pe.Code,
			Message: pe.Message,
		}
	} else {
		apiError = ErrorResponse{
			Code:    errors.CodeInternal,
			Message: "An unexpected error occurred",
		}
	}

	return Envelop{
		Status:        StatusError,
		Error:         &apiError,
		CorrelationId: correlationId,
	}
}