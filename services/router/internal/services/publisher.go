package services

import (
	"context"
	"net/http"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/ingest"
)

type Credentials struct {
	Authorization string
	Address       string
}

type Publisher struct {
	ingest *ingest.Publisher
}

func (p *Publisher) Upload(ctx context.Context, credentials Credentials, in adapter.UploadParams) (adapter.Submission, error) {
	return p.ingest.Upload(ctx, in, credentials.forward)
}

func (p *Publisher) Revise(ctx context.Context, credentials Credentials, in adapter.ReviseParams) (adapter.Submission, error) {
	return p.ingest.Revise(ctx, in, credentials.forward)
}

func (p *Publisher) Update(ctx context.Context, credentials Credentials, in adapter.UpdateParams) (adapter.Skill, error) {
	return p.ingest.Update(ctx, in, credentials.forward)
}

func (c Credentials) forward(_ context.Context, request *http.Request) error {
	request.Header.Set("Authorization", c.Authorization)
	request.Header.Set("X-Forwarded-For", c.Address)
	return nil
}
