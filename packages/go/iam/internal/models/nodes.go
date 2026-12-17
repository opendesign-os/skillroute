package models

type NodePath struct {
	Node string `path:"node" doc:"Slug path of the node, URL-encoded as a whole; earlier paths of a renamed or moved node still resolve; * is the platform" example:"acme%2Fbilling"`
}

type Node struct {
	ID      int64  `json:"id"`
	Type    string `json:"type" doc:"Display type, such as platform, tenant, department, namespace or personal; only personal changes how permissions apply"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Path    string `json:"path" doc:"IDs from the platform to the node, separated by dots"`
	Address string `json:"address" doc:"Slug path; * for the platform" example:"acme/billing"`
	Status  string `json:"status" enum:"active,archived" doc:"archived: takes no new resources; existing ones stay"`
}

type Nodes struct {
	Nodes []Node `json:"nodes"`
}

type NodeQuery struct {
	Status string `query:"status" enum:"active,archived"`
}

type NodeDraft struct {
	ParentID int64  `json:"parent_id" minimum:"1" doc:"Parent node; 1, the platform, creates a tenant"`
	Type     string `json:"type" minLength:"1" maxLength:"64" doc:"Display type such as tenant, department or namespace"`
	Slug     string `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$"`
	Name     string `json:"name" minLength:"1" maxLength:"200"`
}

type NodeInput struct {
	Body NodeDraft
}

type NodeChange struct {
	Type     *string `json:"type,omitempty" minLength:"1" maxLength:"64"`
	Slug     *string `json:"slug,omitempty" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"New slug; tenant and personal space slugs never change; the old path stays as an alias"`
	Name     *string `json:"name,omitempty" minLength:"1" maxLength:"200"`
	ParentID *int64  `json:"parent_id,omitempty" minimum:"1" doc:"New parent inside the same tenant; the old path stays as an alias"`
	Status   *string `json:"status,omitempty" enum:"active,archived"`
}

type UpdateNodeInput struct {
	NodePath
	Body NodeChange
}
