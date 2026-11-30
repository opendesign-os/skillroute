package value_objects

import (
	"slices"
	"strings"
)

const (
	Error   = "error"
	Warning = "warning"
)

type Finding struct {
	Severity string `json:"severity" enum:"error,warning" doc:"error 阻止入库，warning 只提示"`
	Field    string `json:"field" doc:"出问题的字段或文件"`
	Message  string `json:"message"`
}

type Invalid struct {
	Findings []Finding
}

func (e *Invalid) Error() string {
	var messages []string
	for _, f := range e.Findings {
		if f.Severity == Error {
			messages = append(messages, f.Message)
		}
	}
	return strings.Join(messages, "；")
}

func Severe(findings []Finding) bool {
	return slices.ContainsFunc(findings, func(f Finding) bool { return f.Severity == Error })
}
