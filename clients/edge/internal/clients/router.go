package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Router struct {
	base   string
	client *http.Client
}

func NewRouter(base string, source oauth2.TokenSource) *Router {
	client := &http.Client{Timeout: 30 * time.Second}
	if source != nil {
		client.Transport = &oauth2.Transport{Source: source}
	}
	return &Router{base: strings.TrimSuffix(base, "/"), client: client}
}

func (r *Router) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	var trace protocol.Trace
	return trace, r.call(ctx, http.MethodPost, "/traces", task, &trace)
}

func (r *Router) List(ctx context.Context, q protocol.SkillQuery) (protocol.Skills, error) {
	query := url.Values{"limit": {strconv.Itoa(int(q.Limit))}}
	if q.After != "" {
		query.Set("after", q.After)
	}
	var page protocol.Skills
	return page, r.call(ctx, http.MethodGet, "/skills?"+query.Encode(), nil, &page)
}

func (r *Router) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	var manifest protocol.Manifest
	return manifest, r.call(ctx, http.MethodGet, "/skills/"+url.PathEscape(skill.Path(in.Skill))+pinned(in.Version), nil, &manifest)
}

func (r *Router) Read(ctx context.Context, in protocol.FilePath) ([]byte, string, error) {
	response, err := r.send(ctx, http.MethodGet, "/files/"+url.PathEscape(skill.Path(in.File))+pinned(in.Version), nil)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	return data, response.Header.Get("Content-Type"), err
}

func (r *Router) Feedback(ctx context.Context, o protocol.Outcome) error {
	return r.call(ctx, http.MethodPost, "/outcomes", o, nil)
}

func (r *Router) Events(ctx context.Context, after int64) (protocol.Events, error) {
	var page protocol.Events
	return page, r.call(ctx, http.MethodGet, "/events?after="+strconv.FormatInt(after, 10), nil, &page)
}

func (r *Router) Commands(ctx context.Context) ([]string, error) {
	var out protocol.Commands
	return out.Commands, r.call(ctx, http.MethodGet, "/commands", nil, &out)
}

func (r *Router) Health(ctx context.Context) (protocol.Health, error) {
	var health protocol.Health
	return health, r.call(ctx, http.MethodGet, "/health", nil, &health)
}

func (r *Router) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	response, err := r.send(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if out == nil {
		return nil
	}
	return json.NewDecoder(response.Body).Decode(out)
}

func (r *Router) send(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, r.base+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 300 {
		return response, nil
	}
	defer func() { _ = response.Body.Close() }()
	problem := rest.Fail(response.StatusCode, fmt.Sprintf("路由服务返回 %d", response.StatusCode))
	_ = json.NewDecoder(response.Body).Decode(problem)
	return nil, problem
}

func pinned(version string) string {
	if version == "" {
		return ""
	}
	return "?version=" + url.QueryEscape(version)
}
