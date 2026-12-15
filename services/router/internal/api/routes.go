package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func register(public, secured huma.API, handler *handlers) {
	huma.Register(public, huma.Operation{OperationID: "health", Method: http.MethodGet, Path: "/health", Summary: "Database and local index status", Tags: []string{"Operations"}, Errors: []int{503}}, handler.Health)

	routing := "Routing"
	huma.Register(secured, huma.Operation{OperationID: "create-trace", Method: http.MethodPost, Path: "/traces", Summary: "Route a task request: recommend, ask or recommend nothing, and write a route record", Tags: []string{routing}, Errors: []int{401, 415, 422}}, handler.CreateTrace)
	huma.Register(secured, huma.Operation{OperationID: "create-outcome", Method: http.MethodPost, Path: "/outcomes", Summary: "Record whether a recommended skill was used and whether it helped", Tags: []string{routing}, Errors: []int{401, 415, 422}}, handler.CreateOutcome)

	skills := "Skills"
	huma.Register(secured, huma.Operation{OperationID: "list-skills", Method: http.MethodGet, Path: "/skills", Summary: "Published skills that are visible to the caller and listed", Tags: []string{skills}, Errors: []int{401}}, handler.ListSkills)
	huma.Register(secured, huma.Operation{OperationID: "get-skill", Method: http.MethodGet, Path: "/skills/{skill}", Summary: "File list and frontmatter of a skill", Tags: []string{skills}, Errors: []int{401, 404, 502}}, handler.GetSkill)
	huma.Register(secured, huma.Operation{OperationID: "read-file", Method: http.MethodGet, Path: "/files/{file}", Summary: "Read the raw bytes of a file by URI; only files in skill directories visible to the caller", Tags: []string{skills}, Errors: []int{401, 404, 502},
		Responses: map[string]*huma.Response{"200": {Content: map[string]*huma.MediaType{"application/octet-stream": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}}}}}, handler.ReadFile)
	huma.Register(secured, huma.Operation{OperationID: "list-events", Method: http.MethodGet, Path: "/events", Summary: "Change events of skills visible to the caller, read incrementally by id", Tags: []string{skills}, Errors: []int{401}}, handler.ListEvents)
	huma.Register(secured, huma.Operation{OperationID: "get-stats", Method: http.MethodGet, Path: "/stats", Summary: "Recommendation, load and feedback counts over the last 30 days for skills visible to the caller, plus requires, successor, duplicate and rival pairs", Tags: []string{"Stats"}, Errors: []int{401}}, handler.GetStats)
	huma.Register(secured, huma.Operation{OperationID: "list-evals", Method: http.MethodGet, Path: "/evals", Summary: "Evaluation runs, newest first (admin:*)", Tags: []string{"Evaluations"}, Errors: []int{401, 403}}, handler.ListEvals)
	huma.Register(secured, huma.Operation{OperationID: "get-eval", Method: http.MethodGet, Path: "/evals/{id}", Summary: "Metrics, confusion matrix, reliability curve, release gate and fitted calibration of an evaluation run (admin:*)", Tags: []string{"Evaluations"}, Errors: []int{401, 403, 404}}, handler.GetEval)
	huma.Register(secured, huma.Operation{OperationID: "list-commands", Method: http.MethodGet, Path: "/commands", Summary: "All commands declared by skills visible to the caller; Edge probes the local machine for them", Tags: []string{skills}, Errors: []int{401}}, handler.ListCommands)
}
