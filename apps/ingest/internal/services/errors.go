package services

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func fail(status int, format string, args ...any) *models.ErrorModel {
	return &models.ErrorModel{Title: http.StatusText(status), Status: status, Detail: fmt.Sprintf(format, args...)}
}

func Invalid(err error) error {
	var invalid *domain.Invalid
	if !errors.As(err, &invalid) {
		return fail(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	problem := fail(http.StatusUnprocessableEntity, "%s", invalid.Error())
	for _, f := range invalid.Findings {
		problem.Errors = append(problem.Errors, models.ErrorDetail{Message: f.Message, Location: f.Field, Value: f.Severity})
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
	var e *models.ErrorModel
	return errors.As(err, &e)
}
