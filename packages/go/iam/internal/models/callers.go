package models

type Account struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

type Entitlement struct {
	Permission string   `json:"permission"`
	Scopes     []string `json:"scopes" doc:"Scopes written as <type>:<id>, such as node:acme/billing, relative:self or skill:42; node:* is the platform"`
}

type Me struct {
	Account       *Account       `json:"account,omitempty" doc:"Absent for tenant and system keys"`
	Tenant        *Node          `json:"tenant,omitempty" doc:"Absent for system keys"`
	Member        *Member        `json:"member,omitempty" doc:"Absent for tenant and system keys; the impersonated member during impersonation"`
	Groups        []Group        `json:"groups"`
	Key           *Key           `json:"key,omitempty" doc:"API key of the request"`
	Client        string         `json:"client,omitempty" doc:"OAuth client of the token"`
	Scopes        []string       `json:"scopes" doc:"OAuth scopes of the token"`
	Impersonation *Impersonation `json:"impersonation,omitempty" doc:"Present while a system admin impersonates the member"`
	Permissions   []Entitlement  `json:"permissions" doc:"Permissions in effect for the caller after deny rules and caps; the console decides which areas to show from it, the service decides every request"`
}
