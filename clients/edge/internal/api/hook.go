package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

const contextLimit = 10000

type Prompt struct {
	Prompt string `json:"prompt"`
	Cwd    string `json:"cwd"`
}

func ReadPrompt(in io.Reader) (Prompt, error) {
	var prompt Prompt
	return prompt, json.NewDecoder(in).Decode(&prompt)
}

func Hook(ctx context.Context, backend adapter.Backend, prompt Prompt, out io.Writer) error {
	if strings.TrimSpace(prompt.Prompt) == "" {
		return nil
	}
	trace, err := backend.Route(ctx, protocol.Task{Request: prompt.Prompt, Harness: "claude-code"})
	if err != nil {
		return err
	}
	text := advise(adapter.Suggest(trace))
	if text == "" {
		return nil
	}
	if runes := []rune(text); len(runes) > contextLimit {
		text = string(runes[:contextLimit])
	}
	return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "UserPromptSubmit", "additionalContext": text}})
}

func advise(result adapter.RouteResult) string {
	switch result.Decision {
	case protocol.Route:
		var b strings.Builder
		b.WriteString("skillroute 为这个请求推荐了下面的技能，开始前按顺序用 load 工具加载：")
		for i, s := range result.Skills {
			fmt.Fprintf(&b, "\n%d. %s", i+1, s.URI)
		}
		if result.Trace != "" {
			fmt.Fprintf(&b, "\nload 时带上 trace=%s。", result.Trace)
		}
		return b.String()
	case protocol.Ambiguous:
		return adapter.Question(result.Skills)
	}
	return ""
}
