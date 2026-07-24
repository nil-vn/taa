package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"recruitment-automation/internal/platform/apperror"
)

type ErrorEnvelope struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Details   []apperror.Detail `json:"details"`
	RequestID string            `json:"request_id"`
}

// HandlerFunc is an HTTP handler that returns an application or internal error.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Handle maps returned errors to the standard API error envelope.
func Handle(handler HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		if err := handler(response, request); err != nil {
			WriteError(response, request, err)
		}
	}
}

// WriteError maps an application failure to a redacted HTTP error response.
func WriteError(response http.ResponseWriter, request *http.Request, err error) {
	status, envelope := errorResponse(request.Context(), err)
	writeJSON(response, status, envelope)
}

func errorResponse(ctx context.Context, err error) (int, ErrorEnvelope) {
	status := http.StatusInternalServerError
	code := "internal_error"
	message := "An internal error occurred."
	details := make([]apperror.Detail, 0)

	var maxBytesError *http.MaxBytesError
	var applicationError *apperror.Error
	switch {
	case errors.As(err, &maxBytesError):
		status = http.StatusRequestEntityTooLarge
		code = "payload_too_large"
		message = "The request payload is too large."
	case errors.Is(err, context.DeadlineExceeded):
		status = http.StatusServiceUnavailable
		code = string(apperror.CodeServiceUnavailable)
		message = apperror.New(apperror.CodeServiceUnavailable).Message()
	case errors.As(err, &applicationError):
		if mappedStatus := statusForCode(applicationError.Code()); mappedStatus != http.StatusInternalServerError {
			status = mappedStatus
			code = string(applicationError.Code())
			message = applicationError.Message()
			details = applicationError.Details()
		}
	}

	return status, ErrorEnvelope{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestID(ctx),
	}
}

func statusForCode(code apperror.Code) int {
	switch code {
	case apperror.CodeInvalidRequest:
		return http.StatusBadRequest
	case apperror.CodeAuthenticationRequired, apperror.CodeInvalidToken:
		return http.StatusUnauthorized
	case apperror.CodeForbidden:
		return http.StatusForbidden
	case apperror.CodeResourceNotFound:
		return http.StatusNotFound
	case apperror.CodeVersionConflict, apperror.CodeInvalidState, apperror.CodeAlreadyExists:
		return http.StatusConflict
	case apperror.CodeValidationFailed:
		return http.StatusUnprocessableEntity
	case apperror.CodeRateLimited:
		return http.StatusTooManyRequests
	case apperror.CodeServiceUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
