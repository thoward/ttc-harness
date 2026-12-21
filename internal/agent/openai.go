package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
)

// OpenAICompatible runs models through any service that offers OpenAI's chat completions API with
// function calling, which covers OpenAI, Gemini, Groq and local servers such as Ollama. It gives the
// model the file tools in files.go. Such services have no standard web tools, so it refuses the Web
// capability: a proctor needs the claude-cli or anthropic backend.
type OpenAICompatible struct {
	Provider string // its name in results, such as "gemini"
	BaseURL  string // up to but not including /chat/completions
	APIKey   string // sent as a bearer token, if set
	HTTP     *http.Client

	mu       sync.Mutex
	sessions map[string][]chatMessage
}

type chatMessage struct {
	Role       string     `json:"role"`
	Content    *string    `json:"content"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`

	// raw is the model's own message, as it sent it. It's sent back as it is: providers add fields
	// that must come back unchanged, such as Gemini's thought signatures on tool calls.
	raw json.RawMessage
}

func (m chatMessage) MarshalJSON() ([]byte, error) {
	if m.raw != nil {
		return m.raw, nil
	}
	type plain chatMessage
	return json.Marshal(plain(m))
}

func (m *chatMessage) UnmarshalJSON(b []byte) error {
	type plain chatMessage
	if err := json.Unmarshal(b, (*plain)(m)); err != nil {
		return err
	}
	m.raw = append(json.RawMessage{}, b...)
	return nil
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (o *OpenAICompatible) Name() string { return o.Provider }

func text(s string) *string { return &s }

func (o *OpenAICompatible) Run(ctx context.Context, req Request) (*Response, error) {
	for _, c := range req.Capabilities {
		if c == Web {
			return nil, fmt.Errorf("%s: models run through it have no web tools; use a claude-cli or anthropic model for the proctor", o.Provider)
		}
	}
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	files := toolsFor(req.Capabilities)
	var tools []map[string]any
	for _, t := range files {
		tools = append(tools, map[string]any{"type": "function", "function": map[string]any{
			"name": t.Name, "description": t.Description,
			"parameters": map[string]any{"type": "object", "properties": t.Schema, "required": t.Required}}})
	}

	o.mu.Lock()
	if o.sessions == nil {
		o.sessions = map[string][]chatMessage{}
	}
	msgs, id := o.sessions[req.Resume], req.Resume
	o.mu.Unlock()
	if req.Resume == "" {
		id = newSessionID()
		if req.SystemPrompt != "" {
			msgs = []chatMessage{{Role: "system", Content: text(req.SystemPrompt)}}
		}
	} else if msgs == nil {
		return nil, fmt.Errorf("%s: no session %q to resume", o.Provider, req.Resume)
	}
	msgs = append(msgs, chatMessage{Role: "user", Content: text(req.Prompt)})

	resp := &Response{SessionID: id}
	models := map[string]bool{}
	for calls := 0; ; calls++ {
		if calls == maxModelCalls {
			return nil, fmt.Errorf("%s: no answer after %d model calls", o.Provider, maxModelCalls)
		}
		body := map[string]any{"model": req.Model, "messages": msgs}
		if len(tools) > 0 {
			body["tools"] = tools
		}
		var out struct {
			Model   string `json:"model"`
			Choices []struct {
				Message      chatMessage `json:"message"`
				FinishReason string      `json:"finish_reason"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if err := o.post(ctx, body, &out); err != nil {
			return nil, err
		}
		if len(out.Choices) == 0 {
			return nil, fmt.Errorf("%s: the reply had no choices", o.Provider)
		}
		resp.Usage.InputTokens += out.Usage.PromptTokens
		resp.Usage.OutputTokens += out.Usage.CompletionTokens
		resp.Usage.Turns++
		if out.Model != "" {
			models[out.Model] = true
		}
		m := out.Choices[0].Message
		if m.Role != "assistant" { // some servers leave the role out: send it back with one
			m.Role, m.raw = "assistant", nil
		}
		msgs = append(msgs, m)
		said := ""
		if m.Content != nil {
			said = strings.TrimSpace(*m.Content)
		}
		if said != "" {
			resp.Steps = append(resp.Steps, Step{Said: said})
		}
		if len(m.ToolCalls) == 0 {
			if out.Choices[0].FinishReason == "length" {
				return nil, fmt.Errorf("%s: the model's reply was cut off at its length limit", o.Provider)
			}
			resp.Text = said
			break
		}
		for _, tc := range m.ToolCalls {
			st, result, _ := callTool(files, req.Dir, tc.Function.Name, tc.Function.Arguments)
			resp.Steps = append(resp.Steps, st)
			msgs = append(msgs, chatMessage{Role: "tool", ToolCallID: tc.ID, Content: text(result)})
		}
	}
	for m := range models {
		resp.Models = append(resp.Models, m)
	}
	o.mu.Lock()
	o.sessions[id] = msgs
	o.mu.Unlock()
	return resp, nil
}

func (o *OpenAICompatible) post(ctx context.Context, body any, out any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(o.BaseURL, "/")+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if o.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+o.APIKey)
	}
	hc := o.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", o.Provider, err)
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode != http.StatusOK {
		msg := string(rb)
		if len(msg) > 500 {
			msg = msg[:500]
		}
		return fmt.Errorf("%s: HTTP %d: %s", o.Provider, resp.StatusCode, msg)
	}
	if err := json.Unmarshal(rb, out); err != nil {
		return fmt.Errorf("%s: unreadable reply: %w", o.Provider, err)
	}
	return nil
}

// Providers are the OpenAI-compatible services ttc knows by name. Each reads its key from the
// environment variable given. "openai-compatible" is any other: its base URL comes from
// OPENAI_BASE_URL.
var Providers = map[string]struct{ BaseURL, KeyEnv string }{
	"openai":            {"https://api.openai.com/v1", "OPENAI_API_KEY"},
	"gemini":            {"https://generativelanguage.googleapis.com/v1beta/openai", "GEMINI_API_KEY"},
	"groq":              {"https://api.groq.com/openai/v1", "GROQ_API_KEY"},
	"ollama":            {"http://localhost:11434/v1", ""},
	"openai-compatible": {"", "OPENAI_API_KEY"},
}

// Backends hands out one backend per provider, so a session started on one is resumed on the same.
type Backends struct {
	mu    sync.Mutex
	known map[string]Backend
}

// For resolves a model as the user gives it, provider:model, to a backend and the model's own name.
// A bare model name means the Claude Code CLI.
func (b *Backends) For(model string) (Backend, string, error) {
	provider, name, ok := strings.Cut(model, ":")
	if !ok {
		provider, name = "claude-cli", model
	}
	if name == "" {
		return nil, "", fmt.Errorf("%q names no model", model)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.known == nil {
		b.known = map[string]Backend{}
	}
	if be, ok := b.known[provider]; ok {
		return be, name, nil
	}
	var be Backend
	switch provider {
	case "claude-cli":
		be = ClaudeCLI{}
	case "anthropic":
		be = NewAnthropic()
	default:
		p, ok := Providers[provider]
		if !ok {
			return nil, "", fmt.Errorf("unknown provider %q in %q: use claude-cli, anthropic, %s", provider, model, providerNames())
		}
		base := p.BaseURL
		if provider == "openai-compatible" {
			if base = os.Getenv("OPENAI_BASE_URL"); base == "" {
				return nil, "", fmt.Errorf("%s needs OPENAI_BASE_URL", model)
			}
		}
		key := ""
		if p.KeyEnv != "" {
			if key = os.Getenv(p.KeyEnv); key == "" && provider != "openai-compatible" {
				return nil, "", fmt.Errorf("%s needs %s set", model, p.KeyEnv)
			}
		}
		be = &OpenAICompatible{Provider: provider, BaseURL: base, APIKey: key}
	}
	b.known[provider] = be
	return be, name, nil
}

func providerNames() string {
	var names []string
	for n := range Providers {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
