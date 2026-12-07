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
)

type Reranker struct {
	url         string
	model       string
	key         string
	instruction string
	http        *http.Client
}

func NewReranker(url, model, key, instruction string) *Reranker {
	return &Reranker{url: url, model: model, key: key, instruction: instruction, http: &http.Client{Timeout: time.Minute}}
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

func (r *Reranker) Score(ctx context.Context, query string, documents []string) ([]float64, error) {
	body, err := json.Marshal(rerank{Model: r.model, Query: query, Documents: documents, TopN: len(documents), Instruction: r.instruction})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if r.key != "" {
		request.Header.Set("Authorization", "Bearer "+r.key)
	}
	response, err := r.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("调用重排模型失败：%w", err)
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("重排模型返回 %d：%s", response.StatusCode, strings.TrimSpace(string(data)))
	}
	var out ranked
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("重排模型的响应无法解析：%w", err)
	}
	scores := make([]float64, len(documents))
	seen := make([]bool, len(documents))
	for _, item := range out.Results {
		if item.Index < 0 || item.Index >= len(documents) {
			return nil, fmt.Errorf("重排模型返回了不存在的序号 %d", item.Index)
		}
		scores[item.Index], seen[item.Index] = item.Score, true
	}
	for i, ok := range seen {
		if !ok {
			return nil, fmt.Errorf("重排模型没有返回第 %d 个文档的分数", i)
		}
	}
	return scores, nil
}
