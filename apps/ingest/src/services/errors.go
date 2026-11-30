package services

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

type Error struct {
	Title  string   `json:"title"`
	Status int      `json:"status"`
	Detail string   `json:"detail"`
	Errors []Detail `json:"errors,omitempty"`
}

type Detail struct {
	Message  string `json:"message"`
	Location string `json:"location,omitempty"`
	Value    any    `json:"value,omitempty"`
}

func (e *Error) Error() string {
	return e.Detail
}

func (e *Error) GetStatus() int {
	return e.Status
}

func (e *Error) ContentType(contentType string) string {
	if contentType == "application/json" {
		return "application/problem+json"
	}
	return contentType
}

func fail(status int, format string, args ...any) *Error {
	return &Error{Title: http.StatusText(status), Status: status, Detail: fmt.Sprintf(format, args...)}
}

func Invalid(err error) error {
	var invalid *value_objects.Invalid
	if !errors.As(err, &invalid) {
		return fail(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	problem := fail(http.StatusUnprocessableEntity, "%s", invalid.Error())
	for _, f := range invalid.Findings {
		problem.Errors = append(problem.Errors, Detail{Message: f.Message, Location: f.Field, Value: f.Severity})
	}
	return problem
}

func Unauthorized(format string, args ...any) error {
	return fail(http.StatusUnauthorized, format, args...)
}

func forbidden(format string, args ...any) error {
	return fail(http.StatusForbidden, format, args...)
}

func missing(format string, args ...any) error {
	return fail(http.StatusNotFound, format, args...)
}

func conflict(format string, args ...any) error {
	return fail(http.StatusConflict, format, args...)
}

func unprocessable(format string, args ...any) error {
	return fail(http.StatusUnprocessableEntity, format, args...)
}

func unavailable(format string, args ...any) error {
	return fail(http.StatusBadGateway, format, args...)
}

func disabled(format string, args ...any) error {
	return fail(http.StatusServiceUnavailable, format, args...)
}

func Expected(err error) bool {
	var e *Error
	return errors.As(err, &e)
}
