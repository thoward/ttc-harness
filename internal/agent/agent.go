// Package agent runs the two models in a study, the participant and the proctor, behind one interface,
// so the harness doesn't depend on how a model is run. The first backend drives the Claude Code
// CLI (`claude -p`); another (for example, the Messages API directly) only has to implement Backend.
package agent

import (
	"context"
	"time"
)

// Capability is what an agent may do, independent of any backend's tool names.
type Capability string

const (
	ReadFiles   Capability = "read"   // read files in its working directory
	SearchFiles Capability = "search" // search and list files in its working directory
	WriteFiles  Capability = "write"  // write files in its working directory
	Web         Capability = "web"    // search and fetch the web
)

type Request struct {
	Model        string
	SystemPrompt string
	Prompt       string
	Dir          string // working directory; file capabilities are confined to it
	Capabilities []Capability
	Resume       string // continue this session, if set
	Timeout      time.Duration
}

// Step is one thing the agent did: a tool call, or something it said.
type Step struct {
	Tool        string         `json:"tool,omitempty"` // the backend's own tool name
	Kind        Capability     `json:"kind,omitempty"` // what the tool does, in backend-neutral terms
	Path        string         `json:"path,omitempty"` // the file or directory it acted on, if any
	Input       map[string]any `json:"input,omitempty"`
	ResultChars int            `json:"result_chars,omitempty"`
	Error       bool           `json:"error,omitempty"`
	Said        string         `json:"said,omitempty"`
	// Set by the harness, not a backend: a question to the proctor and its answer.
	Asked  string `json:"asked,omitempty"`
	Expert string `json:"expert,omitempty"`
}

// Usage is what one call consumed. Token counts come from the backend's own accounting, not
// estimates. InputTokens includes cached input: it measures what the model processed, which
// doesn't depend on whether a cache happened to be warm.
type Usage struct {
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	Turns        int     `json:"turns"`
	CostUSD      float64 `json:"cost_usd"`
}

func (u *Usage) Add(o Usage) {
	u.InputTokens += o.InputTokens
	u.OutputTokens += o.OutputTokens
	u.Turns += o.Turns
	u.CostUSD += o.CostUSD
}

func (u Usage) Tokens() int { return u.InputTokens + u.OutputTokens }

type Response struct {
	SessionID string
	Text      string // the agent's final message
	Steps     []Step
	Usage     Usage
	Models    []string // the models the backend reports actually answering
}

type Backend interface {
	Name() string
	Run(ctx context.Context, req Request) (*Response, error)
}
