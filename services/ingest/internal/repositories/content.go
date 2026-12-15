package repositories

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

func Load(ctx context.Context, storage *content.Storage, uri string, files []skill.File) (map[string][]byte, error) {
	owner := skill.Owner(uri)
	data := make(map[string][]byte, len(files))
	for _, file := range files {
		body, err := storage.Read(ctx, owner, file)
		if err != nil {
			return nil, err
		}
		data[file.Path] = body
	}
	return data, nil
}
