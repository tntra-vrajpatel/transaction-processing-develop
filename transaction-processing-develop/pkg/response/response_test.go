package response

import (
	"testing"
	"github.com/PayWithSpireInc/transaction-processing/pkg/validation/errors"
)

func TestSuccessResponse(t *testing.T) {

	data := map[string]string{
		"id": "123",
	}

	resp := Success(data, "corr-123")

	if resp.Status != StatusSuccess {
		t.Fatalf("expected success status")
	}

	if resp.Data == nil {
		t.Fatalf("expected data")
	}

	if resp.CorrelationId != "corr-123" {
		t.Fatalf("correlation id mismatch")
	}
}

func TestErrorResponse_WithPlatformError(t *testing.T) {

	err := errors.NewValidationError(
		errors.CodeInvalidPAN,
		"invalid pan",
		"card",
	)

	resp := Error(err, "corr-456")

	if resp.Status != StatusError {
		t.Fatalf("expected error status")
	}

	if resp.Error == nil {
		t.Fatalf("expected error payload")
	}

	if resp.Error.Code != errors.CodeInvalidPAN {
		t.Fatalf("unexpected error code")
	}
}

func TestErrorResponse_GenericError(t *testing.T) {

	err := errors.NewInternalError("internal failure", nil)

	resp := Error(err, "corr-789")

	if resp.Status != StatusError {
		t.Fatalf("expected error status")
	}

	if resp.Error.Code == "" {
		t.Fatalf("expected error code")
	}
}