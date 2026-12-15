package repositories

import (
	"context"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

func Load(ctx context.Context, storage *content.Storage, uri string, files []skill.File) (domain.Content, error) {
	owner := skill.Owner(uri)
	c := domain.Content{Files: files, Data: map[string][]byte{}}
	for _, f := range files {
		data, err := storage.Read(ctx, owner, f)
		if err != nil {
			return c, err
		}
		c.Data[f.Path] = data
	}
	c.Document, _ = domain.Parse(c.Data[skill.Filename], "")
	if raw, ok := c.Data[domain.ScriptsFile]; ok {
		c.Scripts, _ = domain.ParseScripts(raw, func(p string) bool { _, ok := c.Data[p]; return ok })
	}
	return c, nil
}
