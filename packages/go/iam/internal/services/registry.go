package services

import (
	"context"
	"encoding/json/v2"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
)

func mapped[S, T any](items []S, convert func(S) T) []T {
	result := make([]T, 0, len(items))
	for _, item := range items {
		result = append(result, convert(item))
	}
	return result
}

func (s *Services) Describe() models.Registry {
	registry := s.registry
	return models.Registry{
		Permissions: mapped(registry.Permissions, func(item domain.Permission) models.Permission { return models.Permission(item) }),
		Roles:       mapped(registry.Roles, func(item domain.Role) models.Preset { return models.Preset(item) }),
		Scopes:      mapped(registry.Scopes, func(item domain.OAuthScope) models.OAuthScope { return models.OAuthScope(item) }),
		Settings:    mapped(registry.Settings, func(item domain.Setting) models.SettingType { return models.SettingType(item) }),
		Requests:    mapped(registry.Requests, func(item domain.RequestType) models.RequestType { return models.RequestType(item) }),
		Resources:   mapped(registry.Resources, func(item domain.Resource) models.ResourceType { return models.ResourceType(item) }),
		Clients:     mapped(registry.Clients, func(item domain.Client) models.Client { return models.Client(item) }),
		Member:      registry.Member,
	}
}

func (s *Services) Publish(ctx context.Context) error {
	document, err := json.Marshal(s.Describe(), json.Deterministic(true))
	if err != nil {
		return err
	}
	return s.store.Queries().PublishRegistry(ctx, document)
}
