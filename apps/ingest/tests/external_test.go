package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
)

type call struct {
	method, path string
	body         map[string]any
}

func encoderReplying(t *testing.T, status int, reply string) (*external.Encoder, *[]call) {
	var calls []call
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(data, &body)
		calls = append(calls, call{r.Method, r.URL.EscapedPath(), body})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(server.Close)
	return external.NewEncoder(server.URL + "/"), &calls
}

var encoded = external.Skill{Version: "sha256:1", Name: "refunds", Description: "d", Body: "b", Questions: []string{"q"},
	Visibility: "internal", OS: []string{}, Commands: []string{"python3"}}

func TestEncoderCalls(t *testing.T) {
	ctx := context.Background()
	client, calls := encoderReplying(t, 200, `{"model":"m","duplicates":[{"uri":"skill://platform/finance/refund","similarity":0.97}]}`)
	require.NoError(t, client.Put(ctx, refundsURI, encoded))
	patched, err := client.Patch(ctx, refundsURI, "public")
	require.NoError(t, err)
	assert.True(t, patched)
	require.NoError(t, client.Delete(ctx, refundsURI))
	found, err := client.Duplicates(ctx, external.Draft{URI: refundsURI, Name: "refunds", Description: "d", Body: "b"})
	require.NoError(t, err)
	assert.Equal(t, "m", found.Model)
	require.Len(t, found.Duplicates, 1)
	assert.Equal(t, 0.97, found.Duplicates[0].Similarity)
	var got []string
	for _, c := range *calls {
		got = append(got, c.method+" "+c.path)
	}
	skill := "/skills/acme%2Fbilling%2Frefunds"
	assert.Equal(t, []string{"PUT " + skill, "PATCH " + skill, "DELETE " + skill, "POST /duplicates"}, got)
	assert.Equal(t, "internal", (*calls)[0].body["visibility"])
	assert.Equal(t, map[string]any{"visibility": "public"}, (*calls)[1].body)
}

func problem(status int, detail string) string {
	data, _ := json.Marshal(map[string]any{"title": http.StatusText(status), "status": status, "detail": detail})
	return string(data)
}

func TestEncoderErrors(t *testing.T) {
	ctx := context.Background()
	missing, _ := encoderReplying(t, 404, problem(404, "技能不存在"))
	patched, err := missing.Patch(ctx, "skill://acme/x", "public")
	assert.NoError(t, err)
	assert.False(t, patched, "patching a missing skill reports false")
	assert.NoError(t, missing.Delete(ctx, "skill://acme/x"), "deleting a missing skill is fine")
	down, _ := encoderReplying(t, 502, problem(502, "召回模型调用失败"))
	assert.True(t, external.Temporary(down.Put(ctx, "skill://acme/x", encoded)))
	bad, _ := encoderReplying(t, 422, problem(422, "请求校验失败"))
	err = bad.Put(ctx, "skill://acme/x", encoded)
	var status *external.StatusError
	require.ErrorAs(t, err, &status)
	assert.Equal(t, 422, status.Status)
	assert.Equal(t, "请求校验失败", status.Detail, "the detail comes from the problem")
	assert.False(t, external.Temporary(err))
	proxy, _ := encoderReplying(t, 503, "upstream unavailable")
	assert.ErrorContains(t, proxy.Delete(ctx, "skill://acme/x"), "upstream unavailable", "a body that is not a problem is kept as is")
	assert.True(t, external.Temporary(external.NewEncoder("http://127.0.0.1:1").Delete(ctx, "skill://acme/x")), "network errors are temporary")
}

type contract struct {
	Paths      map[string]map[string]any `json:"paths"`
	Components struct {
		Schemas map[string]struct {
			Properties map[string]any `json:"properties"`
			Required   []string       `json:"required"`
		} `json:"schemas"`
	} `json:"components"`
}

func load(t *testing.T, path string) contract {
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var spec contract
	require.NoError(t, json.Unmarshal(raw, &spec))
	return spec
}

func TestEncoderRequestsMatchTheContract(t *testing.T) {
	spec := load(t, "../../encoder/docs/openapi.json")
	for path, methods := range map[string][]string{"/skills/{skill}": {"put", "patch", "delete"}, "/duplicates": {"post"}} {
		for _, method := range methods {
			assert.NotNil(t, spec.Paths[path][method], "%s %s", method, path)
		}
	}
	check := func(schema string, value any) {
		data, _ := json.Marshal(value)
		var fields map[string]any
		_ = json.Unmarshal(data, &fields)
		contract := spec.Components.Schemas[schema]
		for field := range fields {
			assert.Contains(t, contract.Properties, field, "%s.%s", schema, field)
		}
		for _, field := range contract.Required {
			assert.Contains(t, fields, field, "%s.%s is required", schema, field)
		}
	}
	check("Skill", encoded)
	check("Visibility", external.Visibility{Visibility: "public"})
	check("Draft", external.Draft{})
	check("Duplicates", external.Duplicates{})
	check("Duplicate", external.Duplicate{})
}

func TestServicesShareTheErrorModel(t *testing.T) {
	ingest := load(t, "../docs/openapi.json")
	encoder := load(t, "../../encoder/docs/openapi.json")
	for _, schema := range []string{"ErrorModel", "ErrorDetail"} {
		require.Contains(t, encoder.Components.Schemas, schema)
		for field := range encoder.Components.Schemas[schema].Properties {
			assert.Contains(t, ingest.Components.Schemas[schema].Properties, field, "%s.%s", schema, field)
		}
	}
	for path, methods := range encoder.Paths {
		for method, operation := range methods {
			responses := operation.(map[string]any)["responses"].(map[string]any)
			assert.Contains(t, responses["default"].(map[string]any)["content"], "application/problem+json", "%s %s", method, path)
		}
	}
}

func chatReplying(t *testing.T, status int, content string, seen *map[string]any) *external.Chat {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/chat/completions", r.URL.Path)
		assert.Equal(t, "Bearer sk-test", r.Header.Get("Authorization"))
		_ = json.NewDecoder(r.Body).Decode(seen)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "x", "object": "chat.completion", "created": 0, "model": "qwen-plus",
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": content}}}})
	}))
	t.Cleanup(server.Close)
	return external.NewChat("qwen-plus", []string{"documents", "data"}, option.WithBaseURL(server.URL+"/v1/"), option.WithAPIKey("sk-test"), option.WithMaxRetries(0))
}

func TestChatAnnotates(t *testing.T) {
	var seen map[string]any
	chat := chatReplying(t, 200, "```json\n{\"domain\":\"documents\",\"tags\":[\"pdf\",\"excel\"],\"requires\":[\"ocr\"],\"questions\":[\"怎么把 PDF 表格转成 Excel\",\"convert pdf tables\"]}\n```", &seen)
	ctx := context.Background()
	a, err := chat.Annotate(ctx, external.Draft{URI: "skill://platform/pdf/extract", Name: "extract", Description: "d", Body: strings.Repeat("正", 20000)}, value_objects.Annotation{})
	require.NoError(t, err)
	assert.Equal(t, "documents", a.Domain)
	assert.Equal(t, "qwen-plus", a.Model)
	assert.Equal(t, "ocr", a.Requires[0].Ref)
	assert.Equal(t, value_objects.Model, a.Requires[0].From)
	assert.Len(t, a.Questions, 2)
	assert.Equal(t, "qwen-plus", seen["model"])
	assert.Equal(t, "json_object", seen["response_format"].(map[string]any)["type"])
	messages := seen["messages"].([]any)
	require.Len(t, messages, 2)
	system := messages[0].(map[string]any)["content"].(string)
	assert.Contains(t, system, "documents、data")
	assert.NotContains(t, system, "作者已经")
	assert.LessOrEqual(t, len([]rune(messages[1].(map[string]any)["content"].(string))), 12000+200, "the body is truncated")
	declared := value_objects.Annotation{Domain: "documents", Tags: []string{"pdf", "excel"}, Requires: []value_objects.Requirement{{Ref: "skill://platform/pdf/ocr"}}}
	_, err = chat.Annotate(ctx, external.Draft{}, declared)
	require.NoError(t, err)
	system = seen["messages"].([]any)[0].(map[string]any)["content"].(string)
	for _, want := range []string{"作者已经在 frontmatter 里声明", "- domain：documents", "- tags：pdf、excel", "- requires：skill://platform/pdf/ocr"} {
		assert.Contains(t, system, want)
	}
}

func TestChatErrors(t *testing.T) {
	var seen map[string]any
	_, err := chatReplying(t, 200, "我不知道", &seen).Annotate(context.Background(), external.Draft{}, value_objects.Annotation{})
	assert.Error(t, err, "non-JSON content")
	_, err = chatReplying(t, 429, "", &seen).Annotate(context.Background(), external.Draft{}, value_objects.Annotation{})
	assert.ErrorContains(t, err, "429")
}
