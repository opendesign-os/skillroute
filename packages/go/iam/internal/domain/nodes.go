package domain

import (
	"strconv"
	"strings"
)

const (
	Personal = "personal"
	Active   = "active"
	Archived = "archived"
	Inactive = "inactive"
	Invited  = "invited"
	Guest    = "guest"
)

type Node struct {
	ID     int64  `json:"id"`
	Type   string `json:"type"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

func (n Node) Root() bool {
	return n.Path == Root
}

func (n Node) Tenant() string {
	return Head(n.Path, 2)
}

func (n Node) Personal() bool {
	return n.Type == Personal
}

func (n Node) Parent() string {
	if n.Root() {
		return ""
	}
	return n.Path[:strings.LastIndexByte(n.Path, '.')]
}

type Tree struct {
	nodes     map[int64]Node
	addresses map[string]int64
	paths     map[string]int64
}

func NewTree(nodes []Node, aliases map[string]int64) *Tree {
	tree := &Tree{nodes: make(map[int64]Node, len(nodes)), addresses: make(map[string]int64, len(nodes)+len(aliases)), paths: make(map[string]int64, len(nodes))}
	for _, node := range nodes {
		tree.nodes[node.ID] = node
		tree.paths[node.Path] = node.ID
	}
	for name, id := range aliases {
		tree.addresses[name] = id
	}
	for _, node := range nodes {
		if !node.Root() {
			tree.addresses[tree.Address(node.ID)] = node.ID
		}
	}
	return tree
}

func (t *Tree) Node(id int64) (Node, bool) {
	node, ok := t.nodes[id]
	return node, ok
}

func (t *Tree) At(path string) (Node, bool) {
	id, ok := t.paths[path]
	if !ok {
		return Node{}, false
	}
	return t.nodes[id], true
}

func (t *Tree) Address(id int64) string {
	node, ok := t.nodes[id]
	if !ok || node.Root() {
		return Everyone
	}
	labels := strings.Split(node.Path, ".")[1:]
	slugs := make([]string, 0, len(labels))
	for _, label := range labels {
		ancestor, _ := strconv.ParseInt(label, 10, 64)
		slugs = append(slugs, t.nodes[ancestor].Slug)
	}
	return strings.Join(slugs, "/")
}

func (t *Tree) Resolve(address string) (Node, bool) {
	if address == Everyone {
		node, ok := t.At(Root)
		return node, ok
	}
	id, ok := t.addresses[address]
	if !ok {
		return Node{}, false
	}
	node, ok := t.nodes[id]
	return node, ok
}

func (t *Tree) Subtree(path string) []Node {
	var nodes []Node
	for _, node := range t.nodes {
		if Below(node.Path, path) {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func (t *Tree) Children(path string) []Node {
	var children []Node
	for _, node := range t.nodes {
		if node.Parent() == path {
			children = append(children, node)
		}
	}
	return children
}

func (t *Tree) Tenants() []Node {
	return t.Children(Root)
}
