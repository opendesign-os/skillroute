package access

import (
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/skill"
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
	if c.User != "" && skill.Owner(path) == c.User {
		return Admin
	}
	if slices.ContainsFunc(c.Admins, func(prefix string) bool { return skill.Covers(prefix, path) }) {
		return Admin
	}
	role := None
	principals := c.Principals()
	for _, grant := range grants {
		if skill.Covers(grant.Prefix, path) && slices.Contains(principals, grant.Principal) {
			if granted, ok := ParseRole(grant.Role); ok && granted > role {
				role = granted
			}
		}
	}
	return role
}

func (c Caller) Prefixes(grants []Grant, need Role) []string {
	prefixes := slices.Clone(c.Admins)
	principals := c.Principals()
	for _, grant := range grants {
		if role, ok := ParseRole(grant.Role); ok && role >= need && slices.Contains(principals, grant.Principal) {
			prefixes = append(prefixes, grant.Prefix)
		}
	}
	return prefixes
}

func (c Caller) Sees(owner, visibility string, role Role) bool {
	switch {
	case role >= Read, visibility == skill.Public:
		return true
	case visibility == skill.Internal:
		return slices.Contains(c.Orgs, owner)
	}
	return false
}

func (c Caller) Inspects(visibility, requested string) bool {
	return c.Reviewer && (visibility == skill.Public || requested == skill.Public)
}

func Coverage(prefixes []string) (bool, []string) {
	paths := make([]string, 0, len(prefixes))
	for _, prefix := range prefixes {
		if prefix == skill.Everything {
			return true, nil
		}
		paths = append(paths, skill.Scheme+prefix+"/")
	}
	return false, paths
}
