package services

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

func (b *base) purge(ctx context.Context, owner string, digests []string) {
	ctx = context.WithoutCancel(ctx)
	for _, digest := range digests {
		err := b.store.Tx(ctx, func(tx *repositories.Tx) error {
			if _, err := tx.LockBlob(ctx, schemas.LockBlobParams{Owner: owner, Digest: digest}); err != nil {
				return err
			}
			if _, err := tx.Orphan(ctx, schemas.OrphanParams{Owner: owner, Digest: digest}); err != nil {
				return err
			}
			return b.drop(ctx, tx, owner, digest)
		})
		if err != nil && !postgres.Missing(err) {
			b.log.WarnContext(ctx, "content deletion failed, leaving it to garbage collection", "owner", owner, "digest", digest, "error", err)
		}
	}
}

func (b *base) drop(ctx context.Context, tx *repositories.Tx, owner, digest string) error {
	if err := b.storage.Delete(ctx, content.Blob(owner, digest)); err != nil {
		return err
	}
	if err := b.storage.Delete(ctx, content.Manifest(owner, digest)); err != nil {
		return err
	}
	return tx.DeleteBlob(ctx, schemas.DeleteBlobParams{Owner: owner, Digest: digest})
}
