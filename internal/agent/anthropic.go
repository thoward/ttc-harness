package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxModelCalls bounds one agent run: a model that keeps calling tools without finishing is
// stopped, and the run errors, rather than running on.
const maxModelCalls = 100

// Anthropic runs models through the Claude API directly (the Messages API), with the file tools in
// files.go and Anthropic's own web search and fetch tools for the Web capability. It needs
// credentials the Anthropic SDK can find: `ant auth login`, or ANTHROPIC_API_KEY.
//
// The model a study pins is the model that answers: a refusal is an error, not a fallback to
// another model.
type Anthropic struct {
	client   anthropic.Client
	mu       sync.Mutex
	sessions map[string]*anthropicSession
}

type anthropicSession struct {
	system    string
	messages  []anthropic.MessageParam
	container string
}

func NewAnthropic(opts ...option.RequestOption) *Anthropic {
	return &Anthropic{client: anthropic.NewClient(opts...), sessions: map[string]*anthropicSession{}}
}

func (a *Anthropic) Name() string { return "anthropic" }

func (a *Anthropic) Run(ctx context.Context, req Request) (*Response, error) {
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	files := toolsFor(req.Capabilities)
	var tools []anthropic.ToolUnionParam
	for _, t := range files {
		tp := anthropic.ToolParam{Name: t.Name, Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{Properties: t.Schema, Required: t.Required}}
		tools = append(tools, anthropic.ToolUnionParam{OfTool: &tp})
	}
	for _, c := range req.Capabilities {
		if c == Web {
			tools = append(tools,
				anthropic.ToolUnionParam{OfWebSearchTool20260318: &anthropic.WebSearchTool20260318Param{}},
				anthropic.ToolUnionParam{OfWebFetchTool20260318: &anthropic.WebFetchTool20260318Param{}})
		}
	}

	a.mu.Lock()
	s, id := a.sessions[req.Resume], req.Resume
	a.mu.Unlock()
	if req.Resume == "" {
		s, id = &anthropicSession{system: req.SystemPrompt}, newSessionID()
	} else if s == nil {
		return nil, fmt.Errorf("anthropic: no session %q to resume", req.Resume)
	}
	// The conversation only ever grows: earlier turns, thinking included, are sent back unchanged.
	s.messages = append(s.messages, anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt)))

	resp := &Response{SessionID: id}
	models := map[string]bool{}
	for calls := 0; ; calls++ {
		if calls == maxModelCalls {
			return nil, fmt.Errorf("anthropic: no answer after %d model calls", maxModelCalls)
		}
		params := anthropic.MessageNewParams{Model: anthropic.Model(req.Model), MaxTokens: 16000,
			Messages: s.messages, Tools: tools}
		if s.system != "" {
			params.System = []anthropic.TextBlockParam{{Text: s.system}}
		}
		if s.container != "" {
			params.Container = anthropic.MessageCreateParamsContainerUnion{OfString: anthropic.String(s.container)}
		}
		msg, err := a.client.Messages.New(ctx, params)
		if err != nil {
			return nil, err // the SDK's errors already say "anthropic"
		}
		s.messages = append(s.messages, msg.ToParam())
		if msg.Container.ID != "" {
			s.container = msg.Container.ID
		}
		u := msg.Usage
		resp.Usage.InputTokens += int(u.InputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens)
		resp.Usage.OutputTokens += int(u.OutputTokens)
		resp.Usage.Turns++
		models[string(msg.Model)] = true

		var results []anthropic.ContentBlockParamUnion
		var text []string
		for _, block := range msg.Content {
			switch b := block.AsAny().(type) {
			case anthropic.TextBlock:
				if t := strings.TrimSpace(b.Text); t != "" {
					text = append(text, t)
					resp.Steps = append(resp.Steps, Step{Said: t})
				}
			case anthropic.ToolUseBlock:
				st, out, isErr := callTool(files, req.Dir, b.Name, b.JSON.Input.Raw())
				resp.Steps = append(resp.Steps, st)
				results = append(results, anthropic.NewToolResultBlock(b.ID, out, isErr))
			case anthropic.ServerToolUseBlock:
				resp.Steps = append(resp.Steps, Step{Tool: string(b.Name), Kind: Web})
			}
		}
		switch msg.StopReason {
		case anthropic.StopReasonToolUse:
			s.messages = append(s.messages, anthropic.NewUserMessage(results...))
			continue
		case anthropic.StopReasonPauseTurn: // a server tool's loop paused: send the conversation back as it is
			continue
		case anthropic.StopReasonRefusal:
			return nil, fmt.Errorf("anthropic: the model declined to answer (%s)", msg.StopDetails.Category)
		case anthropic.StopReasonMaxTokens:
			return nil, fmt.Errorf("anthropic: the model's reply was cut off at its 16,000-token limit")
		}
		resp.Text = strings.Join(text, "\n\n")
		break
	}
	for m := range models {
		resp.Models = append(resp.Models, m)
	}
	a.mu.Lock()
	a.sessions[id] = s
	a.mu.Unlock()
	return resp, nil
}

func newSessionID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}
