package encoder

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/opendesign-os/skillroute/packages/go/problem"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../services/encoder/docs/openapi.json

type doer struct {
	client *http.Client
}

func (d doer) Do(request *http.Request) (*http.Response, error) {
	response, err := d.client.Do(request)
	if err != nil || response.StatusCode < http.StatusMultipleChoices {
		return response, err
	}
	defer func() { _ = response.Body.Close() }()
	return nil, problem.Decode(response)
}

func New(server string) (*ClientWithResponses, error) {
	return NewClientWithResponses(server, WithHTTPClient(doer{client: &http.Client{Timeout: time.Minute, Transport: otelhttp.NewTransport(nil)}}))
}

func Temporary(err error) bool {
	switch status := problem.Status(err); status {
	case 0:
		return err != nil
	case http.StatusTooManyRequests:
		return true
	default:
		return status >= http.StatusInternalServerError
	}
}
