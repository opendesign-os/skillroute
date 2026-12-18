package models

type TenantPath struct {
	Tenant int64 `path:"tenant" doc:"Tenant ID, which is the node ID of the tenant"`
}

type Tenant struct {
	ID       int64  `json:"id" doc:"Tenant ID, which is the node ID of the tenant"`
	Slug     string `json:"slug" doc:"Identifier of the tenant and first segment of its slug paths; never changes"`
	Name     string `json:"name" doc:"Display name"`
	MemberID string `json:"member_id" doc:"Member ID of the signed-in account in this tenant"`
	Status   string `json:"status" enum:"invited,active" doc:"invited: an invitation waiting for acceptance; selecting the tenant accepts it. active: the account is an active member, or a member was created for its email and selecting the tenant links it"`
}

type Tenants struct {
	Tenants   []Tenant `json:"tenants" doc:"Tenants the account can enter, sorted by slug"`
	Installed bool     `json:"installed" doc:"Whether the first tenant exists; the account that creates it becomes the system administrator"`
}

type TenantDraft struct {
	Slug string `json:"slug" minLength:"1" maxLength:"64" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"Identifier of the tenant, unique on the platform; never changes"`
	Name string `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
}

type TenantInput struct {
	Body TenantDraft
}
