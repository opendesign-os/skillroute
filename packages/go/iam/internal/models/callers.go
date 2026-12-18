package models

type Account struct {
	ID       string `json:"id" doc:"Account ID in the login service"`
	Email    string `json:"email" doc:"Email address of the account"`
	Name     string `json:"name" doc:"Display name of the account"`
	Username string `json:"username" doc:"Username of the account, which also names its personal spaces as ~<username>; empty when the account has none"`
}

type Entitlement struct {
	Permission string   `json:"permission" doc:"Permission name, such as iam.members.read"`
	Scopes     []string `json:"scopes" doc:"Where the permission applies, written as <type>:<id>: node:<slug path> for a node and everything below it (node:* is the whole platform), relative:self for the caller's own member record and personal space, relative:member for the caller and everyone reporting to them, or <resource type>:<id> for one product resource such as skill:42"`
}

type Me struct {
	Account       *Account       `json:"account,omitempty" doc:"Account of the caller; absent for tenant and system keys"`
	Tenant        *Node          `json:"tenant,omitempty" doc:"Tenant the caller acts in; absent for system keys"`
	Member        *Member        `json:"member,omitempty" doc:"Absent for tenant and system keys; the impersonated member during impersonation"`
	Groups        []Group        `json:"groups" doc:"Groups the member belongs to, sorted by slug; empty for tenant and system keys"`
	Key           *Key           `json:"key,omitempty" doc:"API key the request was made with; absent for OAuth tokens"`
	Client        string         `json:"client,omitempty" doc:"OAuth client ID of the token; absent for API keys"`
	Scopes        []string       `json:"scopes" doc:"OAuth scopes granted to the token; empty for API keys"`
	Impersonation *Impersonation `json:"impersonation,omitempty" doc:"Present while a system admin impersonates the member"`
	Permissions   []Entitlement  `json:"permissions" doc:"Permissions in effect for the caller after deny rules and caps; the console decides which areas to show from it, the service decides every request"`
}
