package entities

import (
	"slices"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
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

func (c Caller) RoleOf(path string, grants []value_objects.Grant) value_objects.Role {
	if c.User != "" && value_objects.Owner(path) == c.User {
		return value_objects.Admin
	}
	if slices.ContainsFunc(c.Admins, func(prefix string) bool { return value_objects.Covers(prefix, path) }) {
		return value_objects.Admin
	}
	role := value_objects.None
	principals := c.Principals()
	for _, g := range grants {
		if value_objects.Covers(g.Prefix, path) && slices.Contains(principals, g.Principal) {
			if r, ok := value_objects.ParseRole(g.Role); ok && r > role {
				role = r
			}
		}
	}
	return role
}

func (c Caller) Sees(owner, visibility string, role value_objects.Role) bool {
	switch {
	case role >= value_objects.Read, visibility == Public:
		return true
	case visibility == Internal:
		return slices.Contains(c.Orgs, owner)
	}
	return false
}

func (c Caller) Inspects(visibility, requested string) bool {
	return c.Reviewer && (visibility == Public || requested == Public)
}
