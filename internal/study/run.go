// Package study runs TTC/ILF studies: a participant works a task from one docset, asking a proctor
// when the docs fall short; the task's checks examine the end state; the result records whether it
// got there (competency), how long that took (TTC), with how much effort, and how often it needed
// help (ILF).
package study

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/thoward/ttc-harness/internal/agent"
	"github.com/thoward/ttc-harness/internal/check"
	"github.com/thoward/ttc-harness/internal/product"
)

//go:embed prompts/participant.md
var ParticipantPrompt string

//go:embed prompts/proctor.md
var FallbackProctorPrompt string

const (
	MaxHelpRounds = 5
	CallTimeout   = 10 * time.Minute
)

type Config struct {
	// Models are given as provider:model (a bare name means the Claude Code CLI); Backends runs them.
	Backends         *agent.Backends
	ParticipantModel string
	ProctorModel     string
	OutDir           string // the batch's directory, where result files go
	BatchID          string
	Version          string // ttc's version, recorded in each result
	Log              io.Writer
	Concurrency      int // runs executing at once; recorded, since it can affect TTC
}

// Effort is the participant's work to reach (or fail to reach) an answer, counted from its own
// transcript. Unlike TTC it doesn't depend on how fast the participant (or the machine it runs
// on) is. Steps are its actions, here tool calls: the measure a human study can count too.
// Tokens are an agent's: everything its model processed (cached or not) and produced.
type Effort struct {
	Steps         int `json:"steps"`
	Tokens        int `json:"tokens"`
	InputTokens   int `json:"input_tokens"`
	OutputTokens  int `json:"output_tokens"`
	Turns         int `json:"turns"`
	DocsCharsRead int `json:"docs_chars_read"`
}

// FileChange is a file the participant added, modified or deleted, with its final content.
type FileChange struct {
	Path    string  `json:"path"`
	Change  string  `json:"change"`
	Content *string `json:"content,omitempty"`
}

type QA struct {
	Question string `json:"question"`
	Answer   string `json:"answer,omitempty"`
	Note     string `json:"note,omitempty"`
}

type Result struct {
	RunID      string `json:"run_id"`
	BatchID    string `json:"batch_id"`
	TTCVersion string `json:"ttc_version"`
	Product    string `json:"product"`
	Customer   string `json:"customer"`
	UseCase    string `json:"use_case"`
	Task       string `json:"task"`
	Role       string `json:"role"`
	Docset     string `json:"docset"`

	// Outcome is "competent" (every check passed), "wrong" (a check failed) or "no-answer" (the
	// participant gave up, or a required check found nothing: no attempt was made).
	Outcome      string `json:"outcome"`
	Competent    bool   `json:"competent"`
	CheckMessage string `json:"check_message"`
	// TTC is wall-clock time from the participant getting the task to ending the run, including
	// time spent waiting for help, as in a human study. HelpSeconds is that waiting time.
	TTCSeconds  float64 `json:"ttc_seconds"`
	HelpSeconds float64 `json:"help_seconds"`
	ILF         int     `json:"ilf"`
	// The most questions the runner answers in a run; questions past it still count toward ILF.
	MaxHelpRounds int    `json:"max_help_rounds"`
	Effort        Effort `json:"effort"`

	// Changes are the files the participant added, modified or deleted, relative to its fixtures, with
	// their final contents; Checks is what each check found, in order, up to the verdict.
	Changes                 []FileChange   `json:"changes"`
	Checks                  []check.Record `json:"checks"`
	QA                      []QA           `json:"qa"`
	FinalParticipantMessage string         `json:"final_participant_message"`

	Backend                   string   `json:"backend"` // the participant's
	ProctorBackend            string   `json:"proctor_backend"`
	ParticipantModel          string   `json:"participant_model"`
	ParticipantModelsReported []string `json:"participant_models_reported"`
	ProctorModel              string   `json:"proctor_model"`
	ProctorTokens             int      `json:"proctor_tokens"`
	CostUSD                   struct {
		Participant float64 `json:"participant"`
		Proctor     float64 `json:"proctor"`
	} `json:"cost_usd"`
	StartedAt      string `json:"started_at"`
	ConcurrentRuns int    `json:"concurrent_runs"`
	// SHA-256 of exactly what the participant and proctor were given, so a rerun can show it used the
	// same docs, task and prompts.
	Inputs struct {
		Docset            string `json:"docset_sha256"`
		Task              string `json:"task_sha256"`
		ParticipantPrompt string `json:"participant_prompt_sha256"`
		ProctorPrompt     string `json:"proctor_prompt_sha256"`
	} `json:"inputs"`

	Transcript []agent.Step `json:"transcript"`
}

// Preflight checks everything a run needs before any model is called.
func Preflight(p *product.Product, t *product.Task, docset string) error {
	if _, err := p.DocsetDir(docset); err != nil {
		return err
	}
	return t.Preflight()
}

func Run(ctx context.Context, cfg Config, p *product.Product, t *product.Task, docset string) (*Result, error) {
	docsDir, err := p.DocsetDir(docset)
	if err != nil {
		return nil, err
	}
	if err := t.Preflight(); err != nil {
		return nil, err
	}
	logf := func(string, ...any) {}
	runID := fmt.Sprintf("%s__%s__%s__%s", p.ID, t.ID, docset, randHex(4))
	if cfg.Log != nil {
		logf = func(f string, a ...any) { fmt.Fprintf(cfg.Log, "[%s] "+f+"\n", append([]any{runID}, a...)...) }
	}

	// The sandbox is outside the repo, so the participant can't reach the checks.
	sandbox, err := os.MkdirTemp("", "ttc-"+runID+"-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(sandbox)
	sandbox, _ = filepath.EvalSymlinks(sandbox)
	if err := copyTree(docsDir, filepath.Join(sandbox, "docs")); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(sandbox, "task.md"), []byte(t.Prompt), 0o644); err != nil {
		return nil, err
	}
	if t.Fixtures != "" {
		if err := copyTree(p.Path(t.Fixtures), sandbox); err != nil {
			return nil, err
		}
	}

	participant, participantModel, err := cfg.Backends.For(cfg.ParticipantModel)
	if err != nil {
		return nil, err
	}
	proctor, _, err := cfg.Backends.For(cfg.ProctorModel)
	if err != nil {
		return nil, err
	}
	r := &Result{RunID: runID, BatchID: cfg.BatchID, TTCVersion: cfg.Version, Product: p.ID, Customer: t.Customer.ID, UseCase: t.UseCase.ID,
		Task: t.ID, Role: t.Role, Docset: docset, Backend: participant.Name(), ProctorBackend: proctor.Name(),
		ParticipantModel: cfg.ParticipantModel, ProctorModel: cfg.ProctorModel,
		StartedAt: time.Now().UTC().Format(time.RFC3339), QA: []QA{}, MaxHelpRounds: MaxHelpRounds,
		ConcurrentRuns: max(cfg.Concurrency, 1)}
	proctorPrompt := p.ProctorPrompt(t)
	if strings.TrimSpace(proctorPrompt) == "" {
		proctorPrompt = FallbackProctorPrompt
	}
	r.Inputs.Docset = treeHash(docsDir)
	r.Inputs.Task = hashTask(p, t)
	r.Inputs.ParticipantPrompt = sha(ParticipantPrompt)
	r.Inputs.ProctorPrompt = sha(proctorPrompt)

	logf("starting participant (docset=%s, model=%s)", docset, cfg.ParticipantModel)
	start := time.Now()
	var usage agent.Usage
	models := map[string]bool{}
	session := ""
	prompt := "Begin. Read task.md and follow its instructions."
	questionPath := filepath.Join(sandbox, "question.txt")

	for round := 0; ; round++ {
		resp, err := participant.Run(ctx, agent.Request{Model: participantModel, SystemPrompt: ParticipantPrompt,
			Prompt: prompt, Dir: sandbox, Resume: session, Timeout: CallTimeout,
			Capabilities: []agent.Capability{agent.ReadFiles, agent.SearchFiles, agent.WriteFiles}})
		if err != nil {
			return nil, fmt.Errorf("participant: %w", err)
		}
		session = resp.SessionID
		usage.Add(resp.Usage)
		for _, m := range resp.Models {
			models[m] = true
		}
		r.Transcript = append(r.Transcript, resp.Steps...)
		r.FinalParticipantMessage = resp.Text

		q, err := os.ReadFile(questionPath)
		if err != nil {
			break // ended its turn without a question: done, or stuck (stuck.txt)
		}
		os.Remove(questionPath)
		question := strings.TrimSpace(string(q))
		r.ILF++ // asking is the help-seeking act, answered or not
		if round >= MaxHelpRounds {
			r.QA = append(r.QA, QA{Question: question, Note: fmt.Sprintf("not answered: the participant used all %d help rounds", MaxHelpRounds)})
			r.Transcript = append(r.Transcript, agent.Step{Asked: question})
			break
		}
		logf("participant asked: %.120s", question)
		helpStart := time.Now()
		answer, err := askProctor(ctx, cfg, proctorPrompt, question)
		r.HelpSeconds += time.Since(helpStart).Seconds()
		if err != nil {
			return nil, fmt.Errorf("proctor: %w", err)
		}
		r.ProctorTokens += answer.Usage.Tokens()
		r.CostUSD.Proctor += answer.Usage.CostUSD
		r.QA = append(r.QA, QA{Question: question, Answer: answer.Text})
		r.Transcript = append(r.Transcript, agent.Step{Asked: question, Expert: answer.Text})
		prompt = "The expert says: " + answer.Text + "\n\nContinue your task."
	}
	r.TTCSeconds = round2(time.Since(start).Seconds())
	r.HelpSeconds = round2(r.HelpSeconds)

	for m := range models {
		r.ParticipantModelsReported = append(r.ParticipantModelsReported, m)
	}
	sort.Strings(r.ParticipantModelsReported)
	r.CostUSD.Participant = usage.CostUSD
	r.Effort = Effort{Tokens: usage.Tokens(), InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens,
		Turns: usage.Turns}
	for _, st := range r.Transcript {
		if st.Tool != "" {
			r.Effort.Steps++
			if readsDocs(st, sandbox) {
				r.Effort.DocsCharsRead += st.ResultChars
			}
		}
	}

	start0 := p.FixturesDir(t)
	changes, err := check.Diff(start0, sandbox)
	if err != nil {
		return nil, err
	}
	r.Changes = []FileChange{}
	for _, c := range changes {
		fc := FileChange{Path: c.Path, Change: c.Change}
		if c.Change != "deleted" {
			if b, err := os.ReadFile(filepath.Join(sandbox, c.Path)); err == nil && len(b) <= 200_000 {
				s := string(b)
				fc.Content = &s
			}
		}
		r.Changes = append(r.Changes, fc)
	}
	verdict, err := t.Evaluate(check.Context{Dir: sandbox, Start: start0, Message: r.FinalParticipantMessage})
	if err != nil {
		return nil, fmt.Errorf("checks: %w", err)
	}
	r.Outcome, r.CheckMessage, r.Checks = verdict.Outcome, verdict.Message, verdict.Records
	r.Competent = verdict.Outcome == check.Competent

	if cfg.OutDir != "" {
		if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
			return nil, err
		}
		b, _ := json.MarshalIndent(r, "", "  ")
		if err := os.WriteFile(filepath.Join(cfg.OutDir, runID+".json"), append(b, '\n'), 0o644); err != nil {
			return nil, err
		}
	}
	logf("%s: %s", strings.ToUpper(r.Outcome), r.CheckMessage)
	logf("TTC=%.0fs  ILF=%d  steps=%d  tokens=%d  docs_chars_read=%d", r.TTCSeconds, r.ILF, r.Effort.Steps, r.Effort.Tokens, r.Effort.DocsCharsRead)
	return r, nil
}

func askProctor(ctx context.Context, cfg Config, system, question string) (*agent.Response, error) {
	// An empty working directory and only web tools: the proctor can't read the repo's answer keys.
	dir, err := os.MkdirTemp("", "ttc-proctor-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	proctor, model, err := cfg.Backends.For(cfg.ProctorModel)
	if err != nil {
		return nil, err
	}
	return proctor.Run(ctx, agent.Request{Model: model, SystemPrompt: system, Prompt: question,
		Dir: dir, Capabilities: []agent.Capability{agent.Web}, Timeout: CallTimeout})
}

// readsDocs: did this tool call pull documentation into the participant's context? Reads count under
// docs/; searches count when they cover docs/ (searching the whole working directory does).
func readsDocs(st agent.Step, sandbox string) bool {
	if st.Kind != agent.ReadFiles && st.Kind != agent.SearchFiles {
		return false
	}
	rel := strings.TrimPrefix(strings.TrimPrefix(st.Path, sandbox), "/")
	if st.Kind == agent.ReadFiles {
		return rel == "docs" || strings.HasPrefix(rel, "docs/")
	}
	pattern, _ := st.Input["pattern"].(string)
	return rel == "" || rel == "." || rel == "docs" || strings.HasPrefix(rel, "docs/") || strings.HasPrefix(pattern, "docs/")
}

// copyTree copies src into dst, skipping dotfiles (a docset's provenance notes, .gitkeep).
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}

// treeHash fingerprints a directory's files (paths and contents), skipping dotfiles as copyTree does.
func treeHash(dir string) string {
	h := sha256.New()
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if rel != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		b, _ := os.ReadFile(path)
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
		h.Write(b)
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

func hashTask(p *product.Product, t *product.Task) string {
	ws := ""
	if t.Fixtures != "" {
		ws = treeHash(p.Path(t.Fixtures))
	}
	return sha(t.Prompt + "\x00" + ws)
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }
