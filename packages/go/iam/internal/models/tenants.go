package models

type TenantPath struct {
	Tenant int64 `path:"tenant" doc:"Tenant ID"`
}

type Tenant struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	MemberID string `json:"member_id"`
	Status   string `json:"status" enum:"invited,active" doc:"invited: an invitation waiting for acceptance; selecting the tenant accepts it"`
}

type Tenants struct {
	Tenants   []Tenant `json:"tenants"`
	Installed bool     `json:"installed" doc:"Whether the first tenant exists; until then creating a tenant needs the installation token from the server log"`
}

type TenantDraft struct {
	Slug  string `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"Never changes"`
	Name  string `json:"name" minLength:"1" maxLength:"200"`
	Token string `json:"token,omitempty" doc:"Installation token from the server log; required for the first tenant"`
}

type TenantInput struct {
	Body TenantDraft
}
