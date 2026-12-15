package locale

import (
	"fmt"
	"io"
	"strings"

	"golang.org/x/text/message"
)

type Error struct {
	format string
	args   []any
}

func New(text string) *Error {
	return &Error{format: text}
}

func Errorf(format string, args ...any) *Error {
	return &Error{format: format, args: args}
}

func (e *Error) Error() string {
	if len(e.args) == 0 {
		return e.format
	}
	return fmt.Sprintf(e.format, e.args...)
}

func (e *Error) Message() (string, []any) {
	return e.format, e.args
}

func (e *Error) Unwrap() []error {
	var errs []error
	for _, argument := range e.args {
		if err, ok := argument.(error); ok {
			errs = append(errs, err)
		}
	}
	return errs
}

func (e *Error) Localize(printer *message.Printer) string {
	if len(e.args) == 0 && strings.Contains(e.format, "%") {
		return e.format
	}
	args := make([]any, len(e.args))
	for i, argument := range e.args {
		args[i] = verbatim{value: argument, printer: printer}
	}
	return printer.Sprintf(e.format, args...)
}

type verbatim struct {
	value   any
	printer *message.Printer
}

func (v verbatim) Format(state fmt.State, verb rune) {
	if nested, ok := v.value.(*Error); ok {
		_, _ = io.WriteString(state, nested.Localize(v.printer))
		return
	}
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), v.value)
}
