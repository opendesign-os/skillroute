package problem

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"golang.org/x/text/message"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const limit = 1 << 20

type ErrorModel struct {
	Type     string        `json:"type,omitempty" format:"uri" default:"about:blank" doc:"URI of the problem type; about:blank when omitted"`
	Title    string        `json:"title" doc:"Standard phrase of the status code"`
	Status   int           `json:"status" doc:"HTTP status code"`
	Detail   string        `json:"detail" doc:"Why this error occurred"`
	Instance string        `json:"instance,omitempty" format:"uri" doc:"URI of this occurrence"`
	Errors   []ErrorDetail `json:"errors,omitempty" doc:"Field-level problems, one per entry"`
	source   *locale.Error
}

type ErrorDetail struct {
	Message  string `json:"message" doc:"What is wrong"`
	Location string `json:"location,omitempty" doc:"Field with the problem, such as body.filter.os, query.limit or path.skill"`
	Value    any    `json:"value,omitzero" doc:"Value received"`
	source   *locale.Error
}

func (e *ErrorModel) Error() string {
	return cmp.Or(e.Detail, e.Title)
}

func (e *ErrorModel) GetStatus() int {
	return e.Status
}

func (e *ErrorModel) ContentType(contentType string) string {
	if contentType == "application/json" {
		return "application/problem+json"
	}
	return contentType
}

func (e *ErrorModel) Localize(printer *message.Printer) *ErrorModel {
	local := *e
	local.Detail = translate(e.source, printer, e.Detail)
	local.Errors = make([]ErrorDetail, len(e.Errors))
	for i, detail := range e.Errors {
		detail.Message = translate(detail.source, printer, detail.Message)
		local.Errors[i] = detail
	}
	return &local
}

func translate(source *locale.Error, printer *message.Printer, fallback string) string {
	if source == nil {
		return fallback
	}
	return source.Localize(printer)
}

func New(status int, source *locale.Error) *ErrorModel {
	return &ErrorModel{Title: http.StatusText(status), Status: status, Detail: source.Error(), source: source}
}

func Field(source *locale.Error, location string, value any) ErrorDetail {
	return ErrorDetail{Message: source.Error(), Location: location, Value: value, source: source}
}

func Fail(status int, format string, args ...any) *ErrorModel {
	return New(status, locale.Errorf(format, args...))
}

func Unauthorized(format string, args ...any) *ErrorModel {
	return Fail(http.StatusUnauthorized, format, args...)
}

func Forbidden(format string, args ...any) *ErrorModel {
	return Fail(http.StatusForbidden, format, args...)
}

func NotFound(format string, args ...any) *ErrorModel {
	return Fail(http.StatusNotFound, format, args...)
}

func Conflict(format string, args ...any) *ErrorModel {
	return Fail(http.StatusConflict, format, args...)
}

func Invalid(format string, args ...any) *ErrorModel {
	return Fail(http.StatusUnprocessableEntity, format, args...)
}

func BadGateway(format string, args ...any) *ErrorModel {
	return Fail(http.StatusBadGateway, format, args...)
}

func Unavailable(format string, args ...any) *ErrorModel {
	return Fail(http.StatusServiceUnavailable, format, args...)
}

func Status(err error) int {
	var failure *ErrorModel
	if errors.As(err, &failure) {
		return failure.Status
	}
	return 0
}

func Decode(response *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(response.Body, limit))
	failure := &ErrorModel{}
	if json.Unmarshal(data, failure) != nil || failure.Title == "" && failure.Detail == "" {
		failure = &ErrorModel{Detail: strings.TrimSpace(string(data))}
	}
	failure.Status = response.StatusCode
	failure.Title = cmp.Or(failure.Title, http.StatusText(response.StatusCode))
	return failure
}
