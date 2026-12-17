package services

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

type Namespaces struct {
	*base
}

func (s *Namespaces) List(ctx context.Context, caller iam.Caller) (models.Namespaces, error) {
	decision, err := s.iam.Decide(ctx, caller, policy.Write)
	if err != nil {
		return models.Namespaces{}, err
	}
	tree := s.iam.Tree()
	var nodes []iam.Node
	var walk func(path string)
	walk = func(path string) {
		for _, node := range tree.Children(path) {
			if node.Status == iam.Active && decision.Covers(s.place(caller, node)) {
				nodes = append(nodes, node)
			}
			if !node.Personal() {
				walk(node.Path)
			}
		}
	}
	walk(iam.Root)
	ids := make([]int64, len(nodes))
	for i, node := range nodes {
		ids[i] = node.ID
	}
	counts, err := s.store.CountSkills(ctx, ids)
	if err != nil {
		return models.Namespaces{}, err
	}
	skills := map[int64]int64{}
	for _, count := range counts {
		skills[count.NodeID] = count.Skills
	}
	list := models.Namespaces{Namespaces: make([]models.Namespace, 0, len(nodes))}
	for _, node := range nodes {
		var review string
		if err := s.setting(ctx, node.ID, policy.Review, &review); err != nil {
			return models.Namespaces{}, err
		}
		list.Namespaces = append(list.Namespaces, models.Namespace{Path: tree.Address(node.ID), Name: cmp.Or(node.Name, node.Slug), Type: node.Type, Skills: skills[node.ID], Review: review})
	}
	slices.SortFunc(list.Namespaces, func(a, b models.Namespace) int { return strings.Compare(a.Path, b.Path) })
	return list, nil
}
