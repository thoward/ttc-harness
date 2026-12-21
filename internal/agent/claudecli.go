package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// ClaudeCLI runs agents with the Claude Code CLI in print mode. It needs `claude` on PATH, logged in.
//
// Confinement: file tools are allowed only inside the working directory (Claude Code's default
// for read-only tools; Write is explicitly allowed), there are no MCP servers, and user and project
// settings are ignored, so nothing on this machine changes what the agent can do.
type ClaudeCLI struct {
	Binary string // default "claude"
}

func (c ClaudeCLI) Name() string { return "claude-cli" }

var claudeTools = map[Capability][]string{
	ReadFiles:   {"Read"},
	SearchFiles: {"Grep", "Glob"},
	WriteFiles:  {"Write"},
	Web:         {"WebSearch", "WebFetch"},
}

func (c ClaudeCLI) Run(ctx context.Context, req Request) (*Response, error) {
	var tools, allowed []string
	for _, cp := range req.Capabilities {
		names, ok := claudeTools[cp]
		if !ok {
			return nil, fmt.Errorf("claude-cli: unknown capability %q", cp)
		}
		tools = append(tools, names...)
		if cp == WriteFiles || cp == Web {
			allowed = append(allowed, names...)
		}
	}
	args := []string{"-p", req.Prompt, "--model", req.Model,
		"--tools", strings.Join(tools, ","),
		"--strict-mcp-config", "--setting-sources", "",
		"--output-format", "stream-json", "--verbose"}
	if len(allowed) > 0 {
		args = append(args, "--allowedTools", strings.Join(allowed, ","))
	}
	if req.Resume != "" {
		args = append(args, "--resume", req.Resume)
	} else {
		args = append(args, "--system-prompt", req.SystemPrompt)
	}
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	bin := c.Binary
	if bin == "" {
		bin = "claude"
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = req.Dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()

	resp := &Response{}
	pending := map[string]int{} // tool_use id -> index in resp.Steps
	var final map[string]any
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var ev map[string]any
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev["type"] == "result" {
			final = ev
		}
		msg, _ := ev["message"].(map[string]any)
		content, _ := msg["content"].([]any)
		for _, b := range content {
			block, _ := b.(map[string]any)
			switch block["type"] {
			case "tool_use":
				input, _ := block["input"].(map[string]any)
				name := str(block["name"])
				path := str(input["file_path"])
				if path == "" {
					path = str(input["path"])
				}
				resp.Steps = append(resp.Steps, Step{Tool: name, Kind: capabilityOf(name), Path: path, Input: input})
				pending[str(block["id"])] = len(resp.Steps) - 1
			case "tool_result":
				i, ok := pending[str(block["tool_use_id"])]
				if !ok {
					continue
				}
				resp.Steps[i].ResultChars = len(resultText(block["content"]))
				resp.Steps[i].Error, _ = block["is_error"].(bool)
			case "text":
				if ev["type"] == "assistant" {
					if t := strings.TrimSpace(str(block["text"])); t != "" {
						resp.Steps = append(resp.Steps, Step{Said: t})
					}
				}
			}
		}
	}
	if final == nil {
		tail := stderr.String()
		if tail == "" {
			tail = stdout.String()
		}
		if len(tail) > 500 {
			tail = tail[len(tail)-500:]
		}
		return nil, fmt.Errorf("claude -p produced no result (%v): %s", runErr, tail)
	}
	resp.SessionID = str(final["session_id"])
	resp.Text = str(final["result"])
	resp.Usage.Turns = int(num(final["num_turns"]))
	// `total_cost_usd` and `modelUsage` are cumulative over a resumed session, so they'd count
	// earlier calls again. `model_usage_since_last_result` is this call alone.
	since, _ := final["model_usage_since_last_result"].(map[string]any)
	if since == nil {
		return nil, fmt.Errorf("claude -p result has no model_usage_since_last_result; this harness needs a newer Claude Code")
	}
	for model, v := range since {
		m, _ := v.(map[string]any)
		resp.Usage.InputTokens += int(num(m["inputTokens"]) + num(m["cacheReadInputTokens"]) + num(m["cacheCreationInputTokens"]))
		resp.Usage.OutputTokens += int(num(m["outputTokens"]))
		resp.Usage.CostUSD += num(m["costUSD"])
		if canon := str(m["canonicalModel"]); canon != "" {
			model = canon
		}
		resp.Models = append(resp.Models, model)
	}
	sort.Strings(resp.Models)
	return resp, nil
}

func capabilityOf(tool string) Capability {
	for cp, names := range claudeTools {
		for _, n := range names {
			if n == tool {
				return cp
			}
		}
	}
	return ""
}

func resultText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		var sb strings.Builder
		for _, b := range t {
			if m, ok := b.(map[string]any); ok {
				sb.WriteString(str(m["text"]))
			}
		}
		return sb.String()
	}
	return ""
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) float64 {
	f, _ := v.(float64)
	return f
}
