// Package httpx defines the shared error type and response envelope every
// handler in every module uses, so error handling is consistent across the
// whole API instead of being reinvented per module.
package httpx

import "net/http"

// AppError is the only error type handlers should return to the shared
// HandleError function. Anything else is treated as an unexpected internal
// error and never leaks its message to the client.
type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func newError(status int, code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status, Err: err}
}

func BadRequest(message string, err error) *AppError {
	return newError(http.StatusBadRequest, "bad_request", message, err)
}

func Unauthorized(message string) *AppError {
	return newError(http.StatusUnauthorized, "unauthorized", message, nil)
}

func Forbidden(message string) *AppError {
	return newError(http.StatusForbidden, "forbidden", message, nil)
}

func NotFound(message string) *AppError {
	return newError(http.StatusNotFound, "not_found", message, nil)
}

func Conflict(message string, err error) *AppError {
	return newError(http.StatusConflict, "conflict", message, err)
}

func Internal(message string, err error) *AppError {
	return newError(http.StatusInternalServerError, "internal_error", message, err)
}
