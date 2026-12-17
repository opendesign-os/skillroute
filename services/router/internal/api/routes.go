package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func register(public, secured huma.API, handler *handlers) {
	huma.Register(public, huma.Operation{OperationID: "health", Method: http.MethodGet, Path: "/health", Summary: "Database and local index status", Tags: []string{"Operations"}, Errors: []int{503}}, handler.Health)

	routing := "Routing"
	huma.Register(secured, huma.Operation{OperationID: "create-trace", Method: http.MethodPost, Path: "/traces", Summary: "Route a task request: recommend, ask or recommend nothing, and write a route record", Tags: []string{routing}, Errors: []int{401, 403, 415, 422}}, handler.CreateTrace)
	huma.Register(secured, huma.Operation{OperationID: "create-outcome", Method: http.MethodPost, Path: "/outcomes", Summary: "Record whether a recommended skill was used and whether it helped", Tags: []string{routing}, Errors: []int{401, 403, 404, 415, 422}}, handler.CreateOutcome)

	skills := "Skills"
	huma.Register(secured, huma.Operation{OperationID: "list-skills", Method: http.MethodGet, Path: "/skills", Summary: "Manifests of the published skills that are listed, visible to the caller and on for them", Tags: []string{skills}, Errors: []int{401, 403, 422, 502}}, handler.ListSkills)
	huma.Register(secured, huma.Operation{OperationID: "get-skill", Method: http.MethodGet, Path: "/skills/{skill}", Summary: "File list and frontmatter of a skill", Tags: []string{skills}, Errors: []int{401, 403, 404, 502}}, handler.GetSkill)
	huma.Register(secured, huma.Operation{OperationID: "read-file", Method: http.MethodGet, Path: "/files/{file}", Summary: "Read the raw bytes of a file by URI; only files of skills visible to the caller and on for them", Tags: []string{skills}, Errors: []int{401, 403, 404, 502},
		Responses: map[string]*huma.Response{"200": {Content: map[string]*huma.MediaType{"application/octet-stream": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}}}}}, handler.ReadFile)
	huma.Register(secured, huma.Operation{OperationID: "list-events", Method: http.MethodGet, Path: "/events", Summary: "Change events of skills visible to the caller, read incrementally by id", Tags: []string{skills}, Errors: []int{401, 403, 422}}, handler.ListEvents)
	huma.Register(secured, huma.Operation{OperationID: "list-commands", Method: http.MethodGet, Path: "/commands", Summary: "All commands declared by skills visible to the caller; Edge probes the local machine for them", Tags: []string{skills}, Errors: []int{401, 403}}, handler.ListCommands)

	calls := "Calls"
	huma.Register(secured, huma.Operation{OperationID: "create-calls", Method: http.MethodPost, Path: "/calls", DefaultStatus: http.StatusAccepted, Summary: "Report calls Edge served from its local cache; the caller comes from the token", Tags: []string{calls}, Errors: []int{401, 403, 415, 422}}, handler.CreateCalls)
	huma.Register(secured, huma.Operation{OperationID: "list-calls", Method: http.MethodGet, Path: "/calls", Summary: "Call records visible to the caller (skills.calls.read), newest first, or by id ascending for incremental pulls", Tags: []string{calls}, Errors: []int{401, 403, 422}}, handler.ListCalls)
	huma.Register(secured, huma.Operation{OperationID: "list-call-facets", Method: http.MethodGet, Path: "/calls/facets", Summary: "Counts per value of each filter field and a histogram by time and outcome, under the same filters as list-calls", Tags: []string{calls}, Errors: []int{401, 403, 422}}, handler.ListCallFacets)
	huma.Register(secured, huma.Operation{OperationID: "export-calls", Method: http.MethodGet, Path: "/calls/export", Summary: "Export the call records matching the filters as CSV or JSON, and write an audit record", Tags: []string{calls}, Errors: []int{401, 403, 422},
		Responses: map[string]*huma.Response{"200": {Content: map[string]*huma.MediaType{"text/csv": {Schema: &huma.Schema{Type: huma.TypeString}}, "application/json": {Schema: &huma.Schema{Ref: "#/components/schemas/Calls"}}}}}}, handler.ExportCalls)

	stats := "Stats"
	huma.Register(secured, huma.Operation{OperationID: "get-stats", Method: http.MethodGet, Path: "/stats", Summary: "Recommendation, load and feedback counts over the last 30 days for skills visible to the caller, plus requires, successor, duplicate and rival pairs", Tags: []string{stats}, Errors: []int{401, 403}}, handler.GetStats)
	huma.Register(secured, huma.Operation{OperationID: "get-usage", Method: http.MethodGet, Path: "/usage", Summary: "Usage totals, trend and breakdown over a period, with the previous period for comparison (skills.stats.read)", Tags: []string{stats}, Errors: []int{401, 403, 422}}, handler.GetUsage)

	evaluations := "Evaluations"
	huma.Register(secured, huma.Operation{OperationID: "list-evals", Method: http.MethodGet, Path: "/evals", Summary: "Evaluation runs, newest first (skills.evals.read)", Tags: []string{evaluations}, Errors: []int{401, 403, 422}}, handler.ListEvals)
	huma.Register(secured, huma.Operation{OperationID: "get-eval", Method: http.MethodGet, Path: "/evals/{id}", Summary: "Metrics, confusion matrix, reliability curve, release gate and fitted calibration of an evaluation run (skills.evals.read)", Tags: []string{evaluations}, Errors: []int{401, 403, 404}}, handler.GetEval)
}
