package encoder

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Client struct {
	base string
	http *http.Client
}

func New(base string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: time.Minute}}
}

type Skill struct {
	Version     string   `json:"version"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Body        string   `json:"body"`
	Questions   []string `json:"questions"`
	Visibility  string   `json:"visibility"`
	OS          []string `json:"os"`
	Commands    []string `json:"commands"`
}

type Visibility struct {
	Visibility string `json:"visibility"`
}

type Draft struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Body        string `json:"body"`
}

type Duplicate struct {
	URI        string  `json:"uri"`
	Similarity float64 `json:"similarity"`
}

type Duplicates struct {
	Model      string      `json:"model"`
	Duplicates []Duplicate `json:"duplicates"`
}

type Filter struct {
	User     string   `json:"user"`
	Orgs     []string `json:"orgs"`
	Prefixes []string `json:"prefixes"`
	OS       string   `json:"os"`
	Commands []string `json:"commands"`
}

type Query struct {
	Text   string `json:"text"`
	Limit  int    `json:"limit"`
	Filter Filter `json:"filter"`
}

type Result struct {
	URI      string  `json:"uri"`
	Score    float64 `json:"score"`
	Question *string `json:"question"`
}

type Results struct {
	Model   string   `json:"model"`
	Results []Result `json:"results"`
}

type Comparison struct {
	Text string   `json:"text"`
	URIs []string `json:"uris"`
}

type Similarity struct {
	Model   string      `json:"model"`
	Overlap [][]float64 `json:"overlap"`
}

type StatusError struct {
	Status int
	Detail string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("编码服务返回 %d：%s", e.Status, e.Detail)
}

func Temporary(err error) bool {
	var status *StatusError
	if errors.As(err, &status) {
		return status.Status == http.StatusTooManyRequests || status.Status >= 500
	}
	return err != nil
}

func (c *Client) Put(ctx context.Context, uri string, s Skill) error {
	return c.call(ctx, http.MethodPut, path(uri), s, nil)
}

func (c *Client) Patch(ctx context.Context, uri, visibility string) (bool, error) {
	err := c.call(ctx, http.MethodPatch, path(uri), Visibility{Visibility: visibility}, nil)
	if missing(err) {
		return false, nil
	}
	return err == nil, err
}

func (c *Client) Delete(ctx context.Context, uri string) error {
	err := c.call(ctx, http.MethodDelete, path(uri), nil, nil)
	if missing(err) {
		return nil
	}
	return err
}

func (c *Client) Duplicates(ctx context.Context, d Draft) (Duplicates, error) {
	var out Duplicates
	err := c.call(ctx, http.MethodPost, "/duplicates", d, &out)
	return out, err
}

func (c *Client) Search(ctx context.Context, q Query) (Results, error) {
	if q.Filter.Orgs == nil {
		q.Filter.Orgs = []string{}
	}
	if q.Filter.Prefixes == nil {
		q.Filter.Prefixes = []string{}
	}
	var out Results
	err := c.call(ctx, http.MethodPost, "/search", q, &out)
	return out, err
}

func (c *Client) Similarity(ctx context.Context, comparison Comparison) (Similarity, error) {
	var out Similarity
	err := c.call(ctx, http.MethodPost, "/similarity", comparison, &out)
	return out, err
}

func path(uri string) string {
	return "/skills/" + url.PathEscape(skill.Path(uri))
}

func missing(err error) bool {
	var status *StatusError
	return errors.As(err, &status) && status.Status == http.StatusNotFound
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("调用编码服务失败：%w", err)
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode >= 300 {
		var problem struct{ Detail string }
		if json.Unmarshal(data, &problem) != nil || problem.Detail == "" {
			problem.Detail = strings.TrimSpace(string(data))
		}
		return &StatusError{Status: response.StatusCode, Detail: problem.Detail}
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}
