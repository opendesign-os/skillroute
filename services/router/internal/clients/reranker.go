package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/opendesign-os/skillroute/packages/go/telemetry"
)

type Options struct {
	URL         string `yaml:"-" json:"url" env:"URL"`
	Model       string `yaml:"-" json:"model" env:"MODEL"`
	Key         string `yaml:"-" json:"-" env:"API_KEY"`
	Instruction string `yaml:"instruction" json:"instruction"`
}

type Reranker struct {
	options Options
	http    *http.Client
}

func NewReranker(options Options) *Reranker {
	return &Reranker{options: options, http: &http.Client{Timeout: time.Minute, Transport: otelhttp.NewTransport(nil)}}
}

type rerank struct {
	Model       string   `json:"model"`
	Query       string   `json:"query"`
	Documents   []string `json:"documents"`
	TopN        int      `json:"top_n"`
	Instruction string   `json:"instruction,omitempty"`
}

type ranked struct {
	Results []struct {
		Index int     `json:"index"`
		Score float64 `json:"relevance_score"`
	} `json:"results"`
}

func (r *Reranker) Score(ctx context.Context, query string, documents []string) (scores []float64, err error) {
	ctx, call := telemetry.Model{Operation: "rerank", Provider: "cohere", Name: r.options.Model, URL: r.options.URL}.Start(ctx)
	defer func() { call.End(err) }()
	body, err := json.Marshal(rerank{Model: r.options.Model, Query: query, Documents: documents, TopN: len(documents), Instruction: r.options.Instruction})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.options.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if r.options.Key != "" {
		request.Header.Set("Authorization", "Bearer "+r.options.Key)
	}
	response, err := r.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("call rerank model: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("rerank model returned %d: %s", response.StatusCode, strings.TrimSpace(string(data)))
	}
	var out ranked
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("parse rerank response: %w", err)
	}
	scores = make([]float64, len(documents))
	seen := make([]bool, len(documents))
	for _, item := range out.Results {
		if item.Index < 0 || item.Index >= len(documents) {
			return nil, fmt.Errorf("rerank model returned unknown index %d", item.Index)
		}
		scores[item.Index], seen[item.Index] = item.Score, true
	}
	for i, ok := range seen {
		if !ok {
			return nil, fmt.Errorf("rerank model returned no score for document %d", i)
		}
	}
	return scores, nil
}
