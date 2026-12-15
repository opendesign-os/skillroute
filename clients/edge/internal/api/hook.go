package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
)

const contextLimit = 10000

var events = []string{"UserPromptSubmit", "BeforeAgent"}

type Prompt struct {
	Event     string `json:"hook_event_name"`
	Prompt    string `json:"prompt"`
	Directory string `json:"cwd"`
}

func ReadPrompt(in io.Reader) (Prompt, error) {
	var prompt Prompt
	if err := json.NewDecoder(in).Decode(&prompt); err != nil {
		return prompt, err
	}
	if !slices.Contains(events, prompt.Event) {
		return prompt, fmt.Errorf("unsupported hook event %q, expected one of %s", prompt.Event, strings.Join(events, ", "))
	}
	return prompt, nil
}

func Hook(ctx context.Context, backend adapter.Backend, prompt Prompt, host string, out io.Writer) (err error) {
	ctx, span := otel.Tracer("github.com/opendesign-os/skillroute/clients/edge/internal/api").Start(ctx, "hook prompt", trace.WithSpanKind(trace.SpanKindServer))
	defer func() { telemetry.End(span, err) }()
	if strings.TrimSpace(prompt.Prompt) == "" {
		return nil
	}
	trace, err := backend.Route(ctx, protocol.Task{Request: prompt.Prompt, Harness: host})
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
	return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": prompt.Event, "additionalContext": text}})
}

func advise(result adapter.RouteResult) string {
	switch result.Decision {
	case protocol.Route:
		var builder strings.Builder
		builder.WriteString("skillroute recommends the skills below for this request. Before you start, load them in order with the load tool:")
		for i, selected := range result.Skills {
			fmt.Fprintf(&builder, "\n%d. %s", i+1, selected.URI)
		}
		if result.Trace != "" {
			fmt.Fprintf(&builder, "\nPass trace=%s to load.", result.Trace)
		}
		return builder.String()
	case protocol.Ambiguous:
		return adapter.Question(result.Skills)
	}
	return ""
}
