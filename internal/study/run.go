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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/thoward/ttc-harness/internal/agent"
	"github.com/thoward/ttc-harness/internal/check"
	"github.com/thoward/ttc-harness/internal/product"
)

//go:embed prompts/participant.md
var ParticipantPrompt string

// HumanPrompt is what a human participant is told; {{DIR}} becomes their working directory.
//
//go:embed prompts/human.md
var HumanPrompt string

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
	Concurrency      int    // runs executing at once; recorded, since it can affect TTC
	Human            *Human // set when the participant is a person, not a model
	NoProctor        bool   // no one answers questions: the participant has only the docs
}

// Human is a person taking part, at a terminal.
type Human struct {
	In           io.Reader
	Out          io.Writer
	ID           string // a pseudonym for the participant, recorded with the result; never a name
	Workdir      string // where to put their working directory (it's kept afterward)
	HumanProctor bool   // a person answers their questions, at the same terminal, instead of a model

	once sync.Once
	ch   chan string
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
	RunID         string `json:"run_id"`
	Participant   string `json:"participant"` // "agent" or "human"
	ParticipantID string `json:"participant_id,omitempty"`
	BatchID       string `json:"batch_id"`
	TTCVersion    string `json:"ttc_version"`
	Product       string `json:"product"`
	Customer      string `json:"customer"`
	UseCase       string `json:"use_case"`
	Task          string `json:"task"`
	Role          string `json:"role"`
	Docset        string `json:"docset"`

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

	// An agent's sandbox is outside the repo, so it can't reach the checks. A person's working
	// directory is where they can find it, and it's kept.
	var sandbox string
	if cfg.Human != nil {
		if sandbox, err = filepath.Abs(filepath.Join(cfg.Human.Workdir, runID)); err == nil {
			err = os.MkdirAll(sandbox, 0o755)
		}
	} else if sandbox, err = os.MkdirTemp("", "ttc-"+runID+"-"); err == nil {
		defer os.RemoveAll(sandbox)
	}
	if err != nil {
		return nil, err
	}
	sandbox, _ = filepath.EvalSymlinks(sandbox)
	if err := copyTree(docsDir, filepath.Join(sandbox, "docs"), false); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(sandbox, "task.md"), []byte(t.Prompt), 0o644); err != nil {
		return nil, err
	}
	if t.Fixtures != "" {
		if err := copyTree(p.Path(t.Fixtures), sandbox, true); err != nil {
			return nil, err
		}
	}

	r := &Result{RunID: runID, Participant: "agent", BatchID: cfg.BatchID, TTCVersion: cfg.Version, Product: p.ID, Customer: t.Customer.ID, UseCase: t.UseCase.ID,
		Task: t.ID, Role: t.Role, Docset: docset,
		ParticipantModel: cfg.ParticipantModel, ProctorModel: cfg.ProctorModel,
		StartedAt: time.Now().UTC().Format(time.RFC3339), QA: []QA{}, MaxHelpRounds: MaxHelpRounds,
		ConcurrentRuns: max(cfg.Concurrency, 1)}
	proctorPrompt := p.ProctorPrompt(t)
	if strings.TrimSpace(proctorPrompt) == "" {
		proctorPrompt = FallbackProctorPrompt
	}
	r.Inputs.Docset = treeHash(docsDir, false)
	r.Inputs.Task = hashTask(p, t)
	// The proctor's input is its prompt and what ttc wraps each question in: both change its answers.
	r.Inputs.ProctorPrompt = sha(proctorPrompt + "\x00" + proctorMessage(nil, ""))
	if cfg.NoProctor {
		r.ProctorBackend, r.ProctorModel, r.Inputs.ProctorPrompt = "none", "", ""
	} else if cfg.Human != nil && cfg.Human.HumanProctor {
		r.ProctorBackend, r.ProctorModel, r.Inputs.ProctorPrompt = "human", "", ""
	} else {
		proctor, _, err := cfg.Backends.For(cfg.ProctorModel)
		if err != nil {
			return nil, err
		}
		r.ProctorBackend = proctor.Name()
	}
	var asked []QA // this run's answered questions, so the proctor sees its earlier answers
	ask := func(question string) (string, error) {
		if cfg.NoProctor {
			return "", errNoProctor
		}
		helpStart := time.Now()
		defer func() { r.HelpSeconds += time.Since(helpStart).Seconds() }()
		if cfg.Human != nil && cfg.Human.HumanProctor {
			return cfg.Human.expert(ctx, question)
		}
		answer, err := askProctor(ctx, cfg, proctorPrompt, proctorMessage(asked, question))
		if err != nil {
			return "", fmt.Errorf("proctor: %w", err)
		}
		asked = append(asked, QA{Question: question, Answer: answer.Text})
		r.ProctorTokens += answer.Usage.Tokens()
		r.CostUSD.Proctor += answer.Usage.CostUSD
		return answer.Text, nil
	}

	var usage agent.Usage
	var start time.Time
	if cfg.Human != nil {
		r.Participant, r.ParticipantID, r.Backend, r.ParticipantModel = "human", cfg.Human.ID, "human", ""
		instructions := humanPrompt(cfg.NoProctor)
		prompt := strings.ReplaceAll(instructions, "{{DIR}}", sandbox)
		r.Inputs.ParticipantPrompt = sha(instructions)
		if start, err = cfg.Human.session(ctx, r, sandbox, prompt, ask); err != nil {
			return nil, err
		}
	} else if start, usage, err = runAgent(ctx, cfg, r, sandbox, ask, logf); err != nil {
		return nil, err
	}
	r.TTCSeconds = round2(time.Since(start).Seconds())
	r.HelpSeconds = round2(r.HelpSeconds)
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
	return finish(cfg, p, t, r, sandbox, logf)
}

// runAgent is the participant's side of a run when it's a model. It returns when the run started.
func runAgent(ctx context.Context, cfg Config, r *Result, sandbox string, ask func(string) (string, error),
	logf func(string, ...any)) (time.Time, agent.Usage, error) {
	var usage agent.Usage
	participant, participantModel, err := cfg.Backends.For(cfg.ParticipantModel)
	if err != nil {
		return time.Time{}, usage, err
	}
	r.Backend = participant.Name()
	system := participantPrompt(participant.Name(), cfg.NoProctor)
	r.Inputs.ParticipantPrompt = sha(system)
	logf("starting participant (docset=%s, model=%s)", r.Docset, cfg.ParticipantModel)
	start := time.Now()
	models := map[string]bool{}
	session := ""
	prompt := "Begin. Read task.md and follow its instructions."
	questionPath := filepath.Join(sandbox, "question.txt")

	for round := 0; ; round++ {
		resp, err := participant.Run(ctx, agent.Request{Model: participantModel, SystemPrompt: system,
			Prompt: prompt, Dir: sandbox, Resume: session, Timeout: CallTimeout,
			Capabilities: []agent.Capability{agent.ReadFiles, agent.SearchFiles, agent.WriteFiles}})
		if err != nil {
			return start, usage, fmt.Errorf("participant: %w", err)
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
		answer, err := ask(question)
		if errors.Is(err, errNoProctor) {
			r.QA = append(r.QA, QA{Question: question, Note: noProctorNote})
			r.Transcript = append(r.Transcript, agent.Step{Asked: question})
			prompt = noProctorReply
			continue
		}
		if err != nil {
			return start, usage, err
		}
		r.QA = append(r.QA, QA{Question: question, Answer: answer})
		r.Transcript = append(r.Transcript, agent.Step{Asked: question, Expert: answer})
		prompt = "The expert says: " + answer + "\n\nContinue your task."
	}

	for m := range models {
		r.ParticipantModelsReported = append(r.ParticipantModelsReported, m)
	}
	sort.Strings(r.ParticipantModelsReported)
	return start, usage, nil
}

// finish grades the ending state and writes the result.
func finish(cfg Config, p *product.Product, t *product.Task, r *Result, sandbox string, logf func(string, ...any)) (*Result, error) {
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
		if err := os.WriteFile(filepath.Join(cfg.OutDir, r.RunID+".json"), append(b, '\n'), 0o644); err != nil {
			return nil, err
		}
	}
	logf("%s: %s", strings.ToUpper(r.Outcome), r.CheckMessage)
	if r.Participant == "human" {
		logf("TTC=%.0fs  ILF=%d", r.TTCSeconds, r.ILF)
	} else {
		logf("TTC=%.0fs  ILF=%d  steps=%d  tokens=%d  docs_chars_read=%d", r.TTCSeconds, r.ILF, r.Effort.Steps, r.Effort.Tokens, r.Effort.DocsCharsRead)
	}
	return r, nil
}

// proctorMessage is what the proctor receives for a question: a note on where the participant's
// docs are, the run's earlier questions with its answers to them, and the question. Each answer is
// a separate call, so without the earlier ones an expert would forget what it said.
func proctorMessage(earlier []QA, question string) string {
	var b strings.Builder
	b.WriteString("A colleague is asking for your help. They're reading their own copy of the documentation, " +
		"in a docs/ folder, so a file path they mention is a path in that copy: it may not be where the page is published.\n\n")
	if len(earlier) > 0 {
		b.WriteString("They've asked you before in this conversation. Their earlier questions and your answers:\n\n")
		for i, qa := range earlier {
			fmt.Fprintf(&b, "<question n=\"%d\">\n%s\n</question>\n<your-answer n=\"%d\">\n%s\n</your-answer>\n\n", i+1, qa.Question, i+1, qa.Answer)
		}
		b.WriteString("Their new question:\n\n")
	} else {
		b.WriteString("Their question:\n\n")
	}
	fmt.Fprintf(&b, "<question>\n%s\n</question>\n", question)
	return b.String()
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

// copyTree copies src into dst. A docset's dotfiles (its provenance notes, .gitkeep) aren't part of it,
// so they're copied only with dots; a task's fixtures are copied whole.
func copyTree(src, dst string, dots bool) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if !dots && rel != "." && strings.HasPrefix(d.Name(), ".") {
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

// treeHash fingerprints a directory's files (paths and contents), with or without dotfiles as copyTree copies them.
func treeHash(dir string, dots bool) string {
	h := sha256.New()
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if !dots && rel != "." && strings.HasPrefix(d.Name(), ".") {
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
		ws = treeHash(p.Path(t.Fixtures), true)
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
