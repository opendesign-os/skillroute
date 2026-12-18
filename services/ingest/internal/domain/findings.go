package domain

import (
	"slices"
	"strings"
)

const (
	Error   = "error"
	Warning = "warning"
)

type Finding struct {
	Severity string `json:"severity" enum:"error,warning" doc:"error blocks ingestion; warning is advisory"`
	Field    string `json:"field" doc:"Field or file with the problem"`
	Message  string `json:"message" doc:"Description of the problem in English, such as SKILL.md is missing"`
}

type Invalid struct {
	Findings []Finding
}

func (e *Invalid) Error() string {
	var messages []string
	for _, finding := range e.Findings {
		if finding.Severity == Error {
			messages = append(messages, finding.Message)
		}
	}
	return strings.Join(messages, "; ")
}

func Severe(findings []Finding) bool {
	return slices.ContainsFunc(findings, func(finding Finding) bool { return finding.Severity == Error })
}
