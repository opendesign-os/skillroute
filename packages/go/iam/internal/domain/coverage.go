package domain

import (
	"slices"
	"time"
)

type Item struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Path string `json:"path"`
}

type Coverage struct {
	All       bool      `json:"all,omitempty"`
	Nodes     []string  `json:"nodes,omitempty"`
	Chains    []string  `json:"chains,omitempty"`
	Members   []string  `json:"members,omitempty"`
	Resources []Item    `json:"resources,omitempty"`
	Self      string    `json:"self,omitempty"`
	Expires   time.Time `json:"-"`
}

type Target struct {
	Path     string
	Personal bool
	Owner    string
	Member   string
	Chain    string
	Type     string
	ID       string
}

func (c Coverage) Empty() bool {
	return !c.All && len(c.Nodes) == 0 && len(c.Chains) == 0 && len(c.Members) == 0 && len(c.Resources) == 0 && c.Self == ""
}

func (c Coverage) Covers(target Target) bool {
	if target.Personal {
		return c.Self != "" && c.Self == target.Owner
	}
	if c.All {
		return true
	}
	if target.Path != "" && slices.ContainsFunc(c.Nodes, func(node string) bool { return Below(target.Path, node) }) {
		return true
	}
	if target.Member != "" && (c.Self == target.Member || slices.Contains(c.Members, target.Member)) {
		return true
	}
	if target.Chain != "" && slices.ContainsFunc(c.Chains, func(chain string) bool { return Below(target.Chain, chain) }) {
		return true
	}
	return target.Type != "" && slices.ContainsFunc(c.Resources, func(item Item) bool { return item.Type == target.Type && item.ID == target.ID })
}

func (c *Coverage) Merge(other Coverage) {
	c.All = c.All || other.All
	c.Nodes = union(c.Nodes, other.Nodes)
	c.Chains = union(c.Chains, other.Chains)
	c.Members = union(c.Members, other.Members)
	for _, item := range other.Resources {
		if !slices.Contains(c.Resources, item) {
			c.Resources = append(c.Resources, item)
		}
	}
	if c.Self == "" {
		c.Self = other.Self
	}
	c.Expires = earliest(c.Expires, other.Expires)
}

func (c Coverage) Intersect(cap Coverage, tenant string) Coverage {
	if cap.All {
		c.Expires = earliest(c.Expires, cap.Expires)
		return c
	}
	result := Coverage{Expires: earliest(c.Expires, cap.Expires)}
	if c.All {
		result.Nodes, result.Resources = cap.Nodes, cap.Resources
	} else {
		for _, node := range c.Nodes {
			for _, limit := range cap.Nodes {
				switch {
				case Below(node, limit):
					result.Nodes = union(result.Nodes, []string{node})
				case Below(limit, node):
					result.Nodes = union(result.Nodes, []string{limit})
				}
			}
		}
		for _, item := range c.Resources {
			if cap.Covers(Target{Path: item.Path, Type: item.Type, ID: item.ID}) {
				result.Resources = append(result.Resources, item)
			}
		}
		for _, item := range cap.Resources {
			if c.Covers(Target{Path: item.Path, Type: item.Type, ID: item.ID}) && !slices.Contains(result.Resources, item) {
				result.Resources = append(result.Resources, item)
			}
		}
	}
	if cap.Self != "" || slices.ContainsFunc(cap.Nodes, func(node string) bool { return Below(tenant, node) }) {
		result.Self = c.Self
		result.Chains = c.Chains
		result.Members = c.Members
	}
	return result
}

func union(values, more []string) []string {
	for _, value := range more {
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	return values
}

func earliest(first, second time.Time) time.Time {
	switch {
	case first.IsZero():
		return second
	case second.IsZero() || first.Before(second):
		return first
	}
	return second
}
