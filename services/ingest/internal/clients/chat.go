package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

const (
	bodyLimit   = 12000
	instruction = `你为技能库里的技能生成元数据。阅读技能的名称、描述和正文，只输出一个 JSON 对象，不要输出其他内容：
{"domain": "…", "tags": ["…"], "requires": ["…"], "questions": ["…"]}
- domain：从这些领域中选一个最贴切的：%s
- tags：3 到 6 个关键概念，每个同时写出中文和英文两种说法（如“退款”和“refund”），用于浏览、筛选和关键词检索；英文用小写
- requires：正文明确要求先使用的其他技能，写技能 URI（skill://…）或技能名；没有就给空数组，不要包含本技能
- questions：10 条用户可能会怎么问，中文 5 条、英文 5 条，各用这种语言里自然的说法，不要逐句互译；用用户的口吻说要完成的任务，不要照抄描述`
	declaration = `
作者已经在 frontmatter 里声明了下面的内容，它们优先生效；你的输出用来补充，不要重复：
%s`
)

type Endpoint struct {
	URL   string `yaml:"url"`
	Model string `yaml:"model"`
	Key   string `yaml:"key"`
}

type Chat struct {
	client  openai.Client
	model   string
	domains []string
}

func NewChat(endpoint Endpoint, domains []string) *Chat {
	client := openai.NewClient(option.WithBaseURL(endpoint.URL), option.WithAPIKey(endpoint.Key))
	return &Chat{client: client, model: endpoint.Model, domains: domains}
}

func (c *Chat) Annotate(ctx context.Context, uri string, doc domain.Document, declared domain.Annotation) (domain.Annotation, error) {
	body := []rune(doc.Body)
	if len(body) > bodyLimit {
		body = body[:bodyLimit]
	}
	system := fmt.Sprintf(instruction, strings.Join(c.domains, "、"))
	if known := describe(declared); known != "" {
		system += fmt.Sprintf(declaration, known)
	}
	completion, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: c.model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(system),
			openai.UserMessage(fmt.Sprintf("URI：%s\n名称：%s\n描述：%s\n\n正文：\n%s", uri, doc.Name, doc.Description, string(body))),
		},
		Temperature:    openai.Float(0.2),
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{OfJSONObject: &openai.ResponseFormatJSONObjectParam{}},
	})
	if err != nil {
		return domain.Annotation{}, fmt.Errorf("调用模型失败：%w", err)
	}
	if len(completion.Choices) == 0 {
		return domain.Annotation{}, fmt.Errorf("模型没有返回结果")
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
		return domain.Annotation{}, fmt.Errorf("模型没有输出合法的 JSON：%s", content)
	}
	requires := make([]domain.Requirement, len(out.Requires))
	for i, ref := range out.Requires {
		requires[i] = domain.Requirement{Ref: ref, From: domain.Model}
	}
	return domain.Annotation{Domain: out.Domain, Tags: out.Tags, Requires: requires, Questions: out.Questions, Model: c.model}, nil
}

func describe(a domain.Annotation) string {
	var lines []string
	if a.Domain != "" {
		lines = append(lines, "- domain："+a.Domain)
	}
	if len(a.Tags) > 0 {
		lines = append(lines, "- tags："+strings.Join(a.Tags, "、"))
	}
	if len(a.Requires) > 0 {
		refs := make([]string, len(a.Requires))
		for i, r := range a.Requires {
			refs[i] = r.Ref
		}
		lines = append(lines, "- requires："+strings.Join(refs, "、"))
	}
	return strings.Join(lines, "\n")
}
