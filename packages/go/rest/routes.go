package rest

import (
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

var descriptions = map[string]string{
	"200": "OK",
	"201": "Created",
	"202": "Accepted; processing in the background",
	"204": "No content",
	"401": "Not authenticated",
	"403": "Permission denied",
	"404": "Resource not found or not visible",
	"409": "Conflict with the current state",
	"413": "Request body too large",
	"415": "Unsupported request body type",
	"422": "Request validation failed",
	"500": "Internal error",
	"502": "Upstream system failed",
	"503": "Service unavailable",
}

func describe(_ *huma.OpenAPI, operation *huma.Operation) {
	for code, response := range operation.Responses {
		response.Description = descriptions[code]
	}
	var causes []string
	if operation.Responses["422"] != nil && !strings.Contains(operation.Description, "422") {
		causes = append(causes, "422 when the request does not match this contract")
	}
	if operation.Responses["500"] != nil {
		causes = append(causes, "500 on an unexpected internal error, whose details are only in the service logs")
	}
	if len(causes) > 0 {
		operation.Description += " Returns " + strings.Join(causes, " and ") + "."
	}
}
