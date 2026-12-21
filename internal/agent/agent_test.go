package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func sandbox(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "docs", "guide"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs", "guide", "span.md"), []byte("# Span\n\nSet span to 3.\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "task.md"), []byte("Set the span.\n"), 0o644)
	secret := filepath.Join(t.TempDir(), "secret.txt")
	os.WriteFile(secret, []byte("answer key"), 0o644)
	os.Symlink(secret, filepath.Join(dir, "link.txt"))
	return dir
}

func TestFileTools(t *testing.T) {
	dir := sandbox(t)
	all := toolsFor([]Capability{ReadFiles, SearchFiles, WriteFiles})
	run := func(name string, in map[string]any) (Step, string, bool) {
		b, _ := json.Marshal(in)
		return callTool(all, dir, name, string(b))
	}
	if st, out, bad := run("read_file", map[string]any{"path": "docs/guide/span.md"}); bad || !strings.Contains(out, "span to 3") ||
		st.Kind != ReadFiles || st.Path != filepath.Join(dir, "docs/guide/span.md") || st.ResultChars != len(out) {
		t.Fatalf("read: %+v %q", st, out)
	}
	for _, p := range []string{"../x", "/etc/passwd", "link.txt", "docs/../../x"} {
		if _, out, bad := run("read_file", map[string]any{"path": p}); !bad {
			t.Errorf("read %s was allowed: %q", p, out)
		}
	}
	if _, out, _ := run("read_file", map[string]any{"path": filepath.Join(dir, "task.md")}); out != "Set the span.\n" {
		t.Errorf("absolute path inside the directory: %q", out)
	}
	if _, out, _ := run("list_files", map[string]any{"pattern": "**/*.md"}); out != "docs/guide/span.md\ntask.md" {
		t.Errorf("list **/*.md: %q", out)
	}
	if _, out, _ := run("list_files", map[string]any{"pattern": "docs/*.md"}); out != "(nothing matched)" {
		t.Errorf("list docs/*.md: %q", out)
	}
	if _, out, _ := run("search_files", map[string]any{"pattern": "span", "glob": "*.md"}); out != "docs/guide/span.md:3: Set span to 3.\ntask.md:1: Set the span." {
		t.Errorf("search: %q", out)
	}
	if _, _, bad := run("write_file", map[string]any{"path": "out/w.json", "content": "{}"}); bad {
		t.Fatal("write refused")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "out/w.json")); string(b) != "{}" {
		t.Errorf("write: %q", b)
	}
	if _, _, bad := run("write_file", map[string]any{"path": "../escape", "content": "x"}); !bad {
		t.Error("write outside was allowed")
	}
	if _, _, bad := callTool(toolsFor([]Capability{ReadFiles}), dir, "write_file", `{"path":"x","content":"y"}`); !bad {
		t.Error("a tool without its capability ran")
	}
}

// fakeOpenAI asks for task.md, then answers with what it read; it checks each request on the way.
func fakeOpenAI(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("request %s auth %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var req struct {
			Model    string        `json:"model"`
			Messages []chatMessage `json:"messages"`
			Tools    []any         `json:"tools"`
		}
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &req)
		last := req.Messages[len(req.Messages)-1]
		w.Header().Set("Content-Type", "application/json")
		usage := `"usage":{"prompt_tokens":100,"completion_tokens":10}`
		switch {
		case last.Role == "user" && len(req.Tools) != 4:
			t.Errorf("tools: %d", len(req.Tools))
		case last.Role == "user":
			fmt.Fprintf(w, `{"model":"m-1","choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,
				"tool_calls":[{"id":"c1","type":"function","extra_content":{"google":{"thought_signature":"sig"}},
				"function":{"name":"read_file","arguments":"{\"path\":\"task.md\"}"}}]}}],%s}`, usage)
			return
		case last.Role == "tool" && !bytes.Contains(raw, []byte(`"thought_signature":"sig"`)):
			t.Error("the model's tool call came back without its extra fields")
		case last.Role == "tool":
			reply, _ := json.Marshal("I read: " + *last.Content)
			fmt.Fprintf(w, `{"model":"m-1","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":%s}}],%s}`, reply, usage)
			return
		}
		http.Error(w, "unexpected", 400)
	}))
}

func TestOpenAICompatible(t *testing.T) {
	srv := fakeOpenAI(t)
	defer srv.Close()
	dir := sandbox(t)
	o := &OpenAICompatible{Provider: "fake", BaseURL: srv.URL + "/v1", APIKey: "k"}
	caps := []Capability{ReadFiles, SearchFiles, WriteFiles}
	resp, err := o.Run(context.Background(), Request{Model: "m", SystemPrompt: "sys", Prompt: "Begin.", Dir: dir, Capabilities: caps})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "I read: Set the span.\n" && resp.Text != "I read: Set the span." || resp.Usage.Turns != 2 || resp.Usage.Tokens() != 220 ||
		len(resp.Steps) != 2 || resp.Steps[0].Tool != "read_file" || resp.Models[0] != "m-1" {
		t.Fatalf("%+v", resp)
	}
	// Resuming continues the same conversation: system, user, assistant, tool, assistant, then the new user message.
	if _, err := o.Run(context.Background(), Request{Model: "m", Prompt: "Again.", Dir: dir, Capabilities: caps, Resume: resp.SessionID}); err != nil {
		t.Fatal(err)
	}
	if n := len(o.sessions[resp.SessionID]); n != 9 {
		t.Errorf("resumed session has %d messages", n)
	}
	if _, err := o.Run(context.Background(), Request{Model: "m", Prompt: "q", Dir: dir, Capabilities: []Capability{Web}}); err == nil {
		t.Error("web capability accepted")
	}
}

// fakeAnthropic plays the Messages API: a tool call, then a final answer.
func fakeAnthropic(t *testing.T, seen *[]map[string]any) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(b, &req)
		*seen = append(*seen, req)
		msgs := req["messages"].([]any)
		last := msgs[len(msgs)-1].(map[string]any)
		w.Header().Set("Content-Type", "application/json")
		usage := `"usage":{"input_tokens":50,"cache_read_input_tokens":50,"output_tokens":10}`
		content, _ := last["content"].([]any)
		first, _ := content[0].(map[string]any)
		if first["type"] == "tool_result" {
			got := fmt.Sprint(first["content"])
			if blocks, ok := first["content"].([]any); ok && len(blocks) > 0 {
				got = fmt.Sprint(blocks[0].(map[string]any)["text"])
			}
			reply, _ := json.Marshal("Done: " + got)
			fmt.Fprintf(w, `{"id":"m2","type":"message","role":"assistant","model":"claude-x","stop_reason":"end_turn",
				"content":[{"type":"text","text":%s}],%s}`, reply, usage)
			return
		}
		fmt.Fprintf(w, `{"id":"m1","type":"message","role":"assistant","model":"claude-x","stop_reason":"tool_use",
			"content":[{"type":"text","text":"Reading."},{"type":"tool_use","id":"t1","name":"write_file","input":{"path":"answer.txt","content":"42"}}],%s}`, usage)
	}))
}

func TestAnthropic(t *testing.T) {
	var seen []map[string]any
	srv := fakeAnthropic(t, &seen)
	defer srv.Close()
	dir := sandbox(t)
	a := NewAnthropic(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
	caps := []Capability{ReadFiles, SearchFiles, WriteFiles}
	resp, err := a.Run(context.Background(), Request{Model: "claude-x", SystemPrompt: "sys", Prompt: "Begin.", Dir: dir, Capabilities: caps})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "answer.txt")); string(b) != "42" {
		t.Errorf("answer.txt: %q", b)
	}
	if resp.Text != "Done: wrote answer.txt" || resp.Usage.InputTokens != 200 || resp.Usage.OutputTokens != 20 || resp.Usage.Turns != 2 ||
		len(resp.Steps) != 3 || resp.Steps[1].Kind != WriteFiles {
		t.Fatalf("%+v", resp)
	}
	if len(seen[0]["tools"].([]any)) != 4 || seen[0]["system"] == nil {
		t.Errorf("first request: %v", seen[0])
	}
	if _, err := a.Run(context.Background(), Request{Model: "claude-x", Prompt: "Again.", Dir: dir, Capabilities: caps, Resume: resp.SessionID}); err != nil {
		t.Fatal(err)
	}
	if n := len(seen[2]["messages"].([]any)); n != 5 { // user, assistant, tool results, assistant, the new user message
		t.Errorf("resumed request sent %d messages", n)
	}
	var proctor []map[string]any
	srv2 := fakeAnthropic(t, &proctor)
	defer srv2.Close()
	a2 := NewAnthropic(option.WithBaseURL(srv2.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
	a2.Run(context.Background(), Request{Model: "claude-x", Prompt: "q", Dir: t.TempDir(), Capabilities: []Capability{Web}})
	tools, _ := json.Marshal(proctor[0]["tools"])
	if !strings.Contains(string(tools), "web_search_20260318") || !strings.Contains(string(tools), "web_fetch_20260318") || strings.Contains(string(tools), "read_file") {
		t.Errorf("proctor tools: %s", tools)
	}
}

func TestBackendsFor(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "x")
	t.Setenv("GEMINI_API_KEY", "")
	var b Backends
	for model, want := range map[string]string{"claude-haiku-5-5": "claude-cli", "anthropic:claude-haiku-5-5": "anthropic",
		"groq:llama": "groq", "ollama:qwen3": "ollama"} {
		be, name, err := b.For(model)
		if err != nil || be.Name() != want || strings.Contains(name, ":") {
			t.Errorf("%s: %v %v %s", model, be, err, name)
		}
	}
	one, _, _ := b.For("groq:a")
	two, _, _ := b.For("groq:b")
	if one != two {
		t.Error("two backends for one provider")
	}
	for _, bad := range []string{"gemini:x", "nope:x", "groq:"} {
		if _, _, err := b.For(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}
