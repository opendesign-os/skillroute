package services

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const typeSetting = "setting"

func (s *Services) Setting(ctx context.Context, node int64, name string) (json.RawMessage, error) {
	setting, ok := s.registry.Setting(name)
	if !ok {
		return nil, locale.Errorf("unknown setting %q", name)
	}
	return s.value(ctx, s.store.Queries(), node, setting)
}

func (s *Services) value(ctx context.Context, queries *schemas.Queries, node int64, setting domain.Setting) (json.RawMessage, error) {
	located, ok := s.Tree().Node(node)
	switch {
	case !ok:
		return setting.Default, nil
	case located.Personal() && setting.Personal != nil:
		return setting.Personal, nil
	}
	rows, err := queries.ChainSettings(ctx, located.Path)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Name == setting.Name {
			return row.Value, nil
		}
	}
	return setting.Default, nil
}

func settable(setting domain.Setting, node domain.Node) bool {
	switch {
	case node.Personal():
		return false
	case node.Root():
		return slices.Contains(setting.Nodes, domain.KindPlatform)
	case domain.Depth(node.Path) == 2 && slices.Contains(setting.Nodes, domain.KindTenant):
		return true
	}
	return slices.Contains(setting.Nodes, domain.KindNode)
}

func conform(schema, value json.RawMessage) error {
	var parsed jsonschema.Schema
	if err := json.Unmarshal(schema, &parsed); err != nil {
		return err
	}
	resolved, err := parsed.Resolve(nil)
	if err != nil {
		return err
	}
	var instance any
	if err := json.Unmarshal(value, &instance); err != nil {
		return err
	}
	return resolved.Validate(instance)
}

func (s *Services) ListSettings(ctx context.Context, caller domain.Caller, input models.NodePath) (models.Settings, error) {
	node, err := s.locate(input.Node)
	if err != nil {
		return models.Settings{}, err
	}
	target := s.Node(node.ID)
	if err := s.see(ctx, caller, target, problem.NotFound("Node %s not found", input.Node), domain.SettingsRead, domain.NodesRead); err != nil {
		return models.Settings{}, err
	}
	if err := s.require(ctx, caller, domain.SettingsRead, target, Record{}); err != nil {
		return models.Settings{}, err
	}
	rows, err := s.store.Queries().ChainSettings(ctx, node.Path)
	if err != nil {
		return models.Settings{}, err
	}
	found := make(map[string]schemas.ChainSettingsRow, len(rows))
	for _, row := range rows {
		found[row.Name] = row
	}
	var result models.Settings
	for _, setting := range s.registry.Settings {
		item := models.Setting{Name: setting.Name, Value: setting.Default}
		row, ok := found[setting.Name]
		switch {
		case node.Personal() && setting.Personal != nil:
			item.Value = setting.Personal
		case ok:
			item.Value, item.NodeID = row.Value, &row.NodeID
		}
		result.Settings = append(result.Settings, item)
	}
	return result, nil
}

func (s *Services) configure(ctx context.Context, caller domain.Caller, input models.SettingPath, action string) (domain.Node, domain.Setting, Record, error) {
	node, err := s.locate(input.Node)
	if err != nil {
		return domain.Node{}, domain.Setting{}, Record{}, err
	}
	target := s.Node(node.ID)
	if err := s.see(ctx, caller, target, problem.NotFound("Node %s not found", input.Node), domain.SettingsRead, domain.SettingsWrite, domain.NodesRead); err != nil {
		return domain.Node{}, domain.Setting{}, Record{}, err
	}
	setting, ok := s.registry.Setting(input.Name)
	if !ok {
		return domain.Node{}, domain.Setting{}, Record{}, problem.NotFound("Setting %s not found", input.Name)
	}
	record := Record{Action: action, Node: node.ID, Object: domain.Reference{Type: typeSetting, ID: input.Name}, Event: true}
	if err := s.authorize(ctx, caller, domain.SettingsWrite, target, record); err != nil {
		return domain.Node{}, domain.Setting{}, Record{}, err
	}
	if node.Root() {
		if err := s.require(ctx, caller, domain.PlatformWrite, target, record); err != nil {
			return domain.Node{}, domain.Setting{}, Record{}, err
		}
	}
	if !settable(setting, node) {
		return domain.Node{}, domain.Setting{}, Record{}, problem.Conflict("Setting %s cannot be set on node %s", input.Name, input.Node)
	}
	return node, setting, record, nil
}

func (s *Services) PutSetting(ctx context.Context, caller domain.Caller, input models.PutSettingInput) (models.Setting, error) {
	node, setting, record, err := s.configure(ctx, caller, input.SettingPath, "iam.settings.update")
	if err != nil {
		return models.Setting{}, err
	}
	value := input.Body.Value
	if err := conform(setting.Schema, value); err != nil {
		return models.Setting{}, invalid("body.value", value, "value does not match the schema of the setting: %v", err)
	}
	err = s.transact(ctx, func(tx pgx.Tx, queries *schemas.Queries) error {
		before, err := s.value(ctx, queries, node.ID, setting)
		if err != nil {
			return err
		}
		if err := queries.PutSetting(ctx, schemas.PutSettingParams{NodeID: node.ID, Name: setting.Name, Value: value}); err != nil {
			return err
		}
		if s.hooks.Changed != nil {
			if err := s.hooks.Changed(ctx, tx, caller, node.ID, setting.Name, value); err != nil {
				return err
			}
		}
		record.Details = change{Before: before, After: value}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Setting{}, err
	}
	s.changed(ctx)
	return models.Setting{Name: setting.Name, Value: value, NodeID: &node.ID}, nil
}

func (s *Services) DeleteSetting(ctx context.Context, caller domain.Caller, input models.SettingPath) error {
	node, setting, record, err := s.configure(ctx, caller, input, "iam.settings.delete")
	if err != nil {
		return err
	}
	err = s.transact(ctx, func(tx pgx.Tx, queries *schemas.Queries) error {
		before, err := s.value(ctx, queries, node.ID, setting)
		if err != nil {
			return err
		}
		removed, err := queries.DeleteSetting(ctx, schemas.DeleteSettingParams{NodeID: node.ID, Name: setting.Name})
		if err != nil {
			return err
		}
		if removed == 0 {
			return problem.NotFound("Setting %s is not set on node %s", setting.Name, input.Node)
		}
		after, err := s.value(ctx, queries, node.ID, setting)
		if err != nil {
			return err
		}
		if s.hooks.Changed != nil {
			if err := s.hooks.Changed(ctx, tx, caller, node.ID, setting.Name, after); err != nil {
				return err
			}
		}
		record.Details = change{Before: before, After: after}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return err
	}
	s.changed(ctx)
	return nil
}
