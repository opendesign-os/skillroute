package content

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"strings"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/s3blob"
	"gocloud.dev/gcerrors"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

var ErrBroken = errors.New("content storage is corrupted")

type Storage struct {
	bucket *blob.Bucket
}

func Open(ctx context.Context, url string) (*Storage, error) {
	bucket, err := blob.OpenBucket(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open content storage %s: %w", url, err)
	}
	return &Storage{bucket: bucket}, nil
}

func (s *Storage) Close() error {
	return s.bucket.Close()
}

func Blob(owner, digest string) string {
	return "o/" + owner + "/blobs/" + address(digest)
}

func Manifest(owner, version string) string {
	return "o/" + owner + "/manifests/" + address(version)
}

func address(digest string) string {
	hash := strings.TrimPrefix(digest, "sha256:")
	return "sha256/" + hash[:2] + "/" + hash
}

func (s *Storage) Put(ctx context.Context, key string, data []byte) error {
	sum := md5.Sum(data)
	return s.bucket.WriteAll(ctx, key, data, &blob.WriterOptions{
		ContentType:  "application/octet-stream",
		CacheControl: "public, max-age=31536000, immutable",
		ContentMD5:   sum[:],
	})
}

func (s *Storage) Ensure(ctx context.Context, key string, data []byte) error {
	exists, err := s.bucket.Exists(ctx, key)
	if err != nil || exists {
		return err
	}
	return s.Put(ctx, key, data)
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	err := s.bucket.Delete(ctx, key)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return nil
	}
	return err
}

func (s *Storage) Read(ctx context.Context, owner string, file skill.File) ([]byte, error) {
	data, err := s.bucket.ReadAll(ctx, Blob(owner, file.Digest))
	switch {
	case gcerrors.Code(err) == gcerrors.NotFound:
		return nil, fmt.Errorf("%w: %s is missing", ErrBroken, file.Path)
	case err != nil:
		return nil, fmt.Errorf("read %s from content storage: %w", file.Path, err)
	case int64(len(data)) != file.Size || skill.Digest(data) != file.Digest:
		return nil, fmt.Errorf("%w: %s does not match its digest", ErrBroken, file.Path)
	}
	return data, nil
}
