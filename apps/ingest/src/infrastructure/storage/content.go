package storage

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"strings"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/memblob"
	_ "gocloud.dev/blob/s3blob"
	"gocloud.dev/gcerrors"

	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

var ErrBroken = errors.New("内容层的数据损坏")

type Storage struct {
	bucket *blob.Bucket
}

func Open(ctx context.Context, url string) (*Storage, error) {
	bucket, err := blob.OpenBucket(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("打开内容层 %s 失败：%w", url, err)
	}
	return &Storage{bucket: bucket}, nil
}

func (s *Storage) Close() error {
	return s.bucket.Close()
}

func Blob(owner, digest string) string {
	return key(owner, "blobs", digest)
}

func Manifest(owner, version string) string {
	return key(owner, "manifests", version)
}

func key(owner, kind, digest string) string {
	hex := strings.TrimPrefix(digest, "sha256:")
	return "o/" + owner + "/" + kind + "/sha256/" + hex[:2] + "/" + hex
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

func (s *Storage) Exists(ctx context.Context, key string) (bool, error) {
	return s.bucket.Exists(ctx, key)
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	err := s.bucket.Delete(ctx, key)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return nil
	}
	return err
}

func (s *Storage) Load(ctx context.Context, uri string, files []value_objects.File) (value_objects.Content, error) {
	owner := value_objects.Owner(uri)
	c := value_objects.Content{Files: files, Data: map[string][]byte{}}
	for _, f := range files {
		data, err := s.bucket.ReadAll(ctx, Blob(owner, f.Digest))
		switch {
		case gcerrors.Code(err) == gcerrors.NotFound:
			return c, fmt.Errorf("%w：缺少 %s", ErrBroken, f.Path)
		case err != nil:
			return c, fmt.Errorf("读取内容层的 %s 失败：%w", f.Path, err)
		case value_objects.Digest(data) != f.Digest:
			return c, fmt.Errorf("%w：%s 与 digest 不一致", ErrBroken, f.Path)
		}
		c.Data[f.Path] = data
	}
	c.Document, _ = domain.Parse(c.Data[value_objects.SkillFile], "")
	if raw, ok := c.Data[value_objects.ScriptsFile]; ok {
		c.Scripts, _ = domain.ParseScripts(raw, func(p string) bool { _, ok := c.Data[p]; return ok })
	}
	return c, nil
}
