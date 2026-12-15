package protocol

type Health struct {
	Database string `json:"database" doc:"Database status"`
	Catalog  int64  `json:"catalog,omitzero" doc:"Catalog version: the largest event id applied to the local index; only the router reports it"`
	Skills   int    `json:"skills,omitzero" doc:"Number of skills in the local index; only the router reports it"`
}
