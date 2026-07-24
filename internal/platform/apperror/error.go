// Package apperror owns transport-independent application failure contracts.
package apperror

import "fmt"

type Code string

const (
	CodeInvalidRequest         Code = "invalid_request"
	CodeAuthenticationRequired Code = "authentication_required"
	CodeInvalidToken           Code = "invalid_token"
	CodeForbidden              Code = "forbidden"
	CodeResourceNotFound       Code = "resource_not_found"
	CodeVersionConflict        Code = "version_conflict"
	CodeInvalidState           Code = "invalid_state"
	CodeAlreadyExists          Code = "already_exists"
	CodeValidationFailed       Code = "validation_failed"
	CodeRateLimited            Code = "rate_limited"
	CodeServiceUnavailable     Code = "service_unavailable"
)

type Detail struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error is a safe application failure that may cross into a transport adapter.
type Error struct {
	code    Code
	message string
	details []Detail
	cause   error
}

// New creates an application failure with the canonical safe message for code.
func New(code Code, details ...Detail) *Error {
	return &Error{
		code:    code,
		message: defaultMessage(code),
		details: append([]Detail(nil), details...),
	}
}

// Wrap preserves an internal cause while exposing only the canonical safe failure.
func Wrap(cause error, code Code, details ...Detail) *Error {
	failure := New(code, details...)
	failure.cause = cause
	return failure
}

func (failure *Error) Error() string {
	return fmt.Sprintf("%s: %s", failure.code, failure.message)
}

func (failure *Error) Unwrap() error {
	return failure.cause
}

func (failure *Error) Code() Code {
	return failure.code
}

func (failure *Error) Message() string {
	return failure.message
}

func (failure *Error) Details() []Detail {
	details := make([]Detail, len(failure.details))
	copy(details, failure.details)
	return details
}

func defaultMessage(code Code) string {
	switch code {
	case CodeInvalidRequest:
		return "The request is invalid."
	case CodeAuthenticationRequired:
		return "Authentication is required."
	case CodeInvalidToken:
		return "The supplied token is invalid."
	case CodeForbidden:
		return "This action is not allowed."
	case CodeResourceNotFound:
		return "The requested resource was not found."
	case CodeVersionConflict:
		return "The resource was modified by another request."
	case CodeInvalidState:
		return "The resource is not in a valid state for this action."
	case CodeAlreadyExists:
		return "The resource already exists."
	case CodeValidationFailed:
		return "One or more fields are invalid."
	case CodeRateLimited:
		return "Too many requests."
	case CodeServiceUnavailable:
		return "The service is temporarily unavailable."
	default:
		return "An internal error occurred."
	}
}
