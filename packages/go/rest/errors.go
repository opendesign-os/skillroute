package rest

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"

	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const (
	invalid     = "Request validation failed"
	required    = "required"
	malformed   = "invalid JSON"
	unsupported = "Unsupported request body type"
)

var aliases = map[string]string{
	"invalid integer": validation.MsgExpectedInteger,
	"invalid float":   validation.MsgExpectedNumber,
	"invalid boolean": validation.MsgExpectedBoolean,
}

var sources sync.Map

func init() {
	huma.DefaultArrayNullable = false
	huma.NewError = fail
	huma.ErrorFormatter = remember
}

func remember(format string, args ...any) string {
	source := locale.Errorf(format, args...)
	text := source.Error()
	if !slices.ContainsFunc(args, func(argument any) bool { _, ok := argument.(error); return ok }) {
		sources.Store(text, source)
	}
	return text
}

func fail(status int, detail string, errs ...error) huma.StatusError {
	var fields []problem.ErrorDetail
	for _, err := range errs {
		if err != nil {
			fields = append(fields, field(status, err))
		}
	}
	if detail == "request body is required" {
		fields = append(fields, problem.Field(locale.New(required), "body", nil))
		detail = "validation failed"
	}
	switch {
	case status == http.StatusUnsupportedMediaType:
		detail, fields = unsupported, nil
	case detail == "validation failed":
		detail = invalid
		if status == http.StatusBadRequest {
			status = http.StatusUnprocessableEntity
		}
	}
	failure := problem.New(status, locale.New(detail))
	failure.Errors = fields
	return failure
}

func field(status int, err error) problem.ErrorDetail {
	original := &huma.ErrorDetail{Message: err.Error()}
	if converted, ok := err.(huma.ErrorDetailer); ok {
		original = converted.ErrorDetail()
	}
	source := locale.New(original.Message)
	if recorded, ok := sources.Load(original.Message); ok {
		source = recorded.(*locale.Error)
	}
	format, args := source.Message()
	location, value := original.Location, original.Value
	switch {
	case format == validation.MsgExpectedRequiredProperty:
		source, location, value = locale.New(required), fmt.Sprintf("%s.%v", location, args[0]), nil
	case strings.HasSuffix(format, " parameter is missing"):
		source, value = locale.New(required), nil
	case format == validation.MsgUnexpectedProperty:
		if parent, ok := value.(map[string]any); ok {
			value = parent[location[strings.LastIndex(location, ".")+1:]]
		}
	case location == "body" && status == http.StatusBadRequest:
		source, value = locale.New(malformed), nil
	case aliases[format] != "":
		source = locale.New(aliases[format])
	}
	return problem.Field(source, location, value)
}
