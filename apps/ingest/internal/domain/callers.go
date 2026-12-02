package domain

import (
	"slices"
)

type Caller struct {
	User     string
	Orgs     []string
	Teams    []string
	Admins   []string
	Reviewer bool
}

func (c Caller) Principals() []string {
	principals := []string{"user:" + c.User}
	for _, team := range c.Teams {
		principals = append(principals, "team:"+team)
	}
	return principals
}

func (c Caller) RoleOf(path string, grants []Grant) Role {
	if c.User != "" && Owner(path) == c.User {
		return Admin
	}
	if slices.ContainsFunc(c.Admins, func(prefix string) bool { return Covers(prefix, path) }) {
		return Admin
	}
	role := None
	principals := c.Principals()
	for _, g := range grants {
		if Covers(g.Prefix, path) && slices.Contains(principals, g.Principal) {
			if r, ok := ParseRole(g.Role); ok && r > role {
				role = r
			}
		}
	}
	return role
}

func (c Caller) Sees(owner, visibility string, role Role) bool {
	switch {
	case role >= Read, visibility == Public:
		return true
	case visibility == Internal:
		return slices.Contains(c.Orgs, owner)
	}
	return false
}

func (c Caller) Inspects(visibility, requested string) bool {
	return c.Reviewer && (visibility == Public || requested == Public)
}
