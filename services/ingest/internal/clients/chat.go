package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/opendesign-os/skillroute/packages/go/telemetry"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

const (
	bodyLimit   = 12000
	instruction = `You generate metadata for a skill in a skill library. Read the skill's name, description and body, and output one JSON object and nothing else:
{"domain": "…", "tags": ["…"], "requires": ["…"], "questions": ["…"]}
- domain: the best fit among these domains: %s
- tags: 3 to 6 key concepts used for browsing, filtering and keyword search; give each concept as two separate items, one in Chinese and one in English (for example "退款", "refund"), never both languages in one item; write English in lowercase
- requires: other skills the body explicitly says to use first, as skill URIs (skill://…) or skill names; an empty array when there are none; never this skill
- questions: 10 ways a user might ask, 5 in Chinese and 5 in English, each phrased naturally in its language rather than translated line by line; state the task in the user's voice instead of copying the description`
	declaration = `
The author already declared the following in the frontmatter, and it takes precedence; your output only fills the gaps, so do not repeat it:
%s`
)

type Endpoint struct {
	URL   string `yaml:"-" env:"BASE_URL"`
	Model string `yaml:"-" env:"MODEL"`
	Key   string `yaml:"-" env:"API_KEY"`
}

type Chat struct {
	client  openai.Client
	model   string
	url     string
	domains []string
}

func NewChat(endpoint Endpoint, domains []string) *Chat {
	client := openai.NewClient(option.WithBaseURL(endpoint.URL), option.WithAPIKey(endpoint.Key), option.WithHTTPClient(&http.Client{Transport: otelhttp.NewTransport(nil)}),
		option.WithMaxRetries(0), option.WithRequestTimeout(3*time.Minute))
	return &Chat{client: client, model: endpoint.Model, url: endpoint.URL, domains: domains}
}

func (c *Chat) Annotate(ctx context.Context, uri string, document domain.Document, declared domain.Annotation) (annotation domain.Annotation, err error) {
	ctx, call := telemetry.Model{Operation: "chat", Provider: "openai", Name: c.model, URL: c.url}.Start(ctx)
	defer func() { call.End(err) }()
	body := []rune(document.Body)
	if len(body) > bodyLimit {
		body = body[:bodyLimit]
	}
	system := fmt.Sprintf(instruction, strings.Join(c.domains, ", "))
	if known := describe(declared); known != "" {
		system += fmt.Sprintf(declaration, known)
	}
	completion, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: c.model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(system),
			openai.UserMessage(fmt.Sprintf("URI: %s\nName: %s\nDescription: %s\n\nBody:\n%s", uri, document.Name, document.Description, string(body))),
		},
		Temperature:    openai.Float(0.2),
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{OfJSONObject: &openai.ResponseFormatJSONObjectParam{}},
	})
	var failure *openai.Error
	if errors.As(err, &failure) && failure.Message != "" {
		return domain.Annotation{}, fmt.Errorf("call model: %w: %s", err, failure.Message)
	}
	if err != nil {
		return domain.Annotation{}, fmt.Errorf("call model: %w", err)
	}
	reasons := make([]string, len(completion.Choices))
	for i, choice := range completion.Choices {
		reasons[i] = choice.FinishReason
	}
	call.Response = &telemetry.Response{ID: completion.ID, Model: completion.Model, Reasons: reasons, Usage: telemetry.Usage{
		Input:      completion.Usage.PromptTokens,
		Output:     completion.Usage.CompletionTokens,
		CacheRead:  completion.Usage.PromptTokensDetails.CachedTokens,
		CacheWrite: completion.Usage.PromptTokensDetails.CacheWriteTokens,
		Reasoning:  completion.Usage.CompletionTokensDetails.ReasoningTokens,
	}}
	if len(completion.Choices) == 0 {
		return domain.Annotation{}, errors.New("model returned no choices")
	}
	content := completion.Choices[0].Message.Content
	start, end := strings.Index(content, "{"), strings.LastIndex(content, "}")
	var out struct {
		Domain    string   `json:"domain"`
		Tags      []string `json:"tags"`
		Requires  []string `json:"requires"`
		Questions []string `json:"questions"`
	}
	if start < 0 || end < start || json.Unmarshal([]byte(content[start:end+1]), &out) != nil {
		return domain.Annotation{}, fmt.Errorf("model returned invalid JSON: %s", content)
	}
	requires := make([]domain.Requirement, len(out.Requires))
	for i, required := range out.Requires {
		requires[i] = domain.Requirement{Ref: required, From: domain.Model}
	}
	return domain.Annotation{Domain: out.Domain, Tags: out.Tags, Requires: requires, Questions: out.Questions, Model: c.model}, nil
}

func describe(annotation domain.Annotation) string {
	var lines []string
	if annotation.Domain != "" {
		lines = append(lines, "- domain: "+annotation.Domain)
	}
	if len(annotation.Tags) > 0 {
		lines = append(lines, "- tags: "+strings.Join(annotation.Tags, ", "))
	}
	if len(annotation.Requires) > 0 {
		references := make([]string, len(annotation.Requires))
		for i, requirement := range annotation.Requires {
			references[i] = requirement.Ref
		}
		lines = append(lines, "- requires: "+strings.Join(references, ", "))
	}
	return strings.Join(lines, "\n")
}
