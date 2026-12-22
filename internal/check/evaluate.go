package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/thoward/ttc-harness/internal/hujson"
	"gopkg.in/yaml.v3"
)

// Context is the end state the checks examine.
type Context struct {
	Dir     string // the participant's working directory at the end of the run
	Start   string // the task's fixtures, as the participant got them ("" if none)
	Message string // the participant's final message
}

// Outcomes of an evaluation.
const (
	Competent = "competent"
	Wrong     = "wrong"
	NoAnswer  = "no-answer"
)

// Record is what one check found.
type Record struct {
	Check   string `json:"check"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

type Verdict struct {
	Outcome string   `json:"outcome"`
	Message string   `json:"message"`
	Records []Record `json:"records"`
}

// Files the runner puts in the working directory, or the participant uses to talk to the runner.
// They aren't part of the end state a diff reports.
var runnerFiles = map[string]bool{"docs": true, "task.md": true, "question.txt": true, "stuck.txt": true}

// Evaluate runs the checks against an end state. An error means the study is broken (an endpoint
// unreachable, a plugin crashing), as opposed to the answer being wrong.
func (s *Suite) Evaluate(ctx Context) (Verdict, error) {
	v := Verdict{Records: []Record{}}
	var err error
	if ctx.Dir, err = filepath.Abs(ctx.Dir); err != nil { // plugins and exec run elsewhere
		return v, err
	}
	if ctx.Start != "" {
		if ctx.Start, err = filepath.Abs(ctx.Start); err != nil {
			return v, err
		}
	}
	if raw, err := os.ReadFile(filepath.Join(ctx.Dir, "stuck.txt")); err == nil {
		v.Outcome, v.Message = NoAnswer, "the participant gave up: "+strings.TrimSpace(string(raw))
		return v, nil
	}
	env := map[string]any{}
	for i, c := range s.Checks {
		name := c.Name(i)
		val, outcome, msg, err := c.act(ctx, env)
		if err != nil {
			return v, fmt.Errorf("%s: %w", name, err)
		}
		if outcome != "" {
			v.Records = append(v.Records, Record{name, false, msg})
			v.Outcome, v.Message = outcome, msg
			return v, nil
		}
		if c.ID != "" && c.Action() != "" { // an id on a check with no action only names it
			env[c.ID] = val
		}
		for _, e := range c.Expect {
			res, err := eval(e.That, env)
			ok, isBool := res.(bool)
			if err != nil || !isBool || !ok {
				msg := interpolate(e.Else, env)
				if err != nil {
					msg += fmt.Sprintf(" (couldn't evaluate the expectation against this answer: %v)", err)
				}
				v.Records = append(v.Records, Record{name, false, msg})
				v.Outcome, v.Message = Wrong, msg
				return v, nil
			}
		}
		v.Records = append(v.Records, Record{Check: name, Passed: true})
	}
	v.Outcome, v.Message = Competent, fmt.Sprintf("all %d checks pass", len(s.Checks))
	return v, nil
}

// act performs the check's action. A non-empty outcome means the answer already failed here.
func (c *Check) act(ctx Context, env map[string]any) (val any, outcome, msg string, err error) {
	nothing := func(what string) (any, string, string, error) {
		if c.Required {
			return nil, NoAnswer, what, nil
		}
		return nil, Wrong, what, nil
	}
	switch c.Action() {
	case "":
		return nil, "", "", nil
	case "value":
		return c.Value, "", "", nil
	case "read":
		raw, err := os.ReadFile(filepath.Join(ctx.Dir, c.Read))
		if err != nil {
			return nothing(c.Read + " doesn't exist")
		}
		v, perr := parse(raw, c.Parse)
		if perr != nil {
			return nil, Wrong, fmt.Sprintf("%s doesn't parse as %s: %v", c.Read, c.Parse, perr), nil
		}
		return v, "", "", nil
	case "message":
		if strings.TrimSpace(ctx.Message) == "" {
			return nothing("the participant's final message is empty")
		}
		v, perr := parse([]byte(ctx.Message), c.Parse)
		if perr != nil {
			return nil, Wrong, fmt.Sprintf("the final message doesn't parse as %s: %v", c.Parse, perr), nil
		}
		return v, "", "", nil
	case "diff":
		changes, err := Diff(ctx.Start, ctx.Dir)
		if err != nil {
			return nil, "", "", err
		}
		if len(changes) == 0 && c.Required {
			// No changes is a result like any other, unless the check says a change is the attempt.
			return nothing("the participant changed nothing")
		}
		list := make([]any, len(changes))
		for i, ch := range changes {
			list[i] = map[string]any{"path": ch.Path, "change": ch.Change}
		}
		return list, "", "", nil
	case "let":
		v, err := eval(c.Let, env)
		if err != nil {
			return nil, Wrong, fmt.Sprintf("couldn't evaluate %s against this answer: %v", c.ID, err), nil
		}
		return v, "", "", nil
	case "http":
		return c.doHTTP(env)
	case "exec":
		return c.doExec(ctx, env)
	case "uses":
		v, err := c.plugin.call(c, ctx, env)
		return v, "", "", err
	}
	return nil, "", "", fmt.Errorf("unknown action %q", c.Action())
}

// numbers makes every whole number in v an int, as YAML and expression literals have them, so that
// the same data compares equal wherever it came from: {"a": 2} parsed from JSON, {a: 2} in a
// checks file and {a: 2} in an expression. Fractions stay float64.
func numbers(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = numbers(e)
		}
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[fmt.Sprint(k)] = numbers(e)
		}
		return m
	case []any:
		for i, e := range x {
			x[i] = numbers(e)
		}
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int(x)
		}
	case int64:
		return int(x)
	case uint64:
		if x < 1<<63 {
			return int(x)
		}
	}
	return v
}

func parse(raw []byte, mode string) (any, error) {
	var v any
	switch mode {
	case "", "text":
		return string(raw), nil
	case "yaml":
		err := yaml.Unmarshal(raw, &v)
		return numbers(v), err
	case "hujson":
		std, err := hujson.Standardize(raw)
		if err != nil {
			return nil, err
		}
		raw = std
	}
	err := json.Unmarshal(raw, &v)
	return numbers(v), err
}

func (c *Check) doHTTP(env map[string]any) (any, string, string, error) {
	h := c.HTTP
	var body []byte
	contentType := ""
	switch {
	case h.JSON != "":
		v, err := eval(h.JSON, env)
		if err != nil {
			return nil, Wrong, fmt.Sprintf("couldn't build the request for %s: %v", c.ID, err), nil
		}
		body, _ = json.Marshal(v)
		contentType = "application/json"
	case h.Text != "":
		v, err := eval(h.Text, env)
		if err != nil {
			return nil, Wrong, fmt.Sprintf("couldn't build the request for %s: %v", c.ID, err), nil
		}
		body = []byte(fmt.Sprint(v))
		contentType = "text/plain"
	}
	method := h.Method
	if method == "" {
		method = http.MethodGet
		if body != nil {
			method = http.MethodPost
		}
	}
	var resp *http.Response
	var err error
	for attempt := 0; attempt < 4; attempt++ { // a dropped connection is retried; an answer is not
		req, rerr := http.NewRequest(method, os.Expand(h.URL, os.Getenv), bytes.NewReader(body))
		if rerr != nil {
			return nil, "", "", rerr
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		for k, v := range h.Headers {
			req.Header.Set(k, os.Expand(v, os.Getenv))
		}
		resp, err = (&http.Client{Timeout: 60 * time.Second}).Do(req)
		if err == nil {
			break
		}
		time.Sleep(time.Duration(1<<attempt) * time.Second)
	}
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var parsed any
	if len(bytes.TrimSpace(raw)) > 0 {
		_ = json.Unmarshal(raw, &parsed)
		parsed = numbers(parsed)
	}
	return map[string]any{"status": resp.StatusCode, "body": parsed, "text": string(raw)}, "", "", nil
}

func (c *Check) doExec(ctx Context, env map[string]any) (any, string, string, error) {
	name := c.Exec[0]
	if strings.Contains(name, "/") && !filepath.IsAbs(name) {
		name = filepath.Join(filepath.Dir(c.File), name)
	}
	cmd := exec.Command(name, c.Exec[1:]...)
	cmd.Dir = ctx.Dir
	cmd.Env = append(os.Environ(), "TTC_WORKDIR="+ctx.Dir, "TTC_START="+ctx.Start, "TTC_MESSAGE="+ctx.Message)
	if c.Stdin != "" {
		v, err := eval(c.Stdin, env)
		if err != nil {
			return nil, Wrong, fmt.Sprintf("couldn't build the input for %s: %v", c.ID, err), nil
		}
		if s, ok := v.(string); ok {
			cmd.Stdin = strings.NewReader(s)
		} else {
			b, _ := json.Marshal(v)
			cmd.Stdin = bytes.NewReader(b)
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else if err != nil {
		return nil, "", "", fmt.Errorf("exec %v: %w", c.Exec, err)
	}
	out, perr := parse(stdout.Bytes(), c.Parse)
	if perr != nil {
		return nil, Wrong, fmt.Sprintf("%s's output doesn't parse as %s: %v", c.ID, c.Parse, perr), nil
	}
	return map[string]any{"exit": code, "stdout": out, "stderr": stderr.String()}, "", "", nil
}

// Change is one file that differs between the starting state and the ending state.
type Change struct {
	Path   string `json:"path"`
	Change string `json:"change"` // added, modified or deleted
}

// Diff compares the ending state with the starting state (the task's fixtures), ignoring the runner's files and
// top-level dotfiles.
func Diff(start, end string) ([]Change, error) {
	a, err := snapshot(start)
	if err != nil {
		return nil, err
	}
	b, err := snapshot(end)
	if err != nil {
		return nil, err
	}
	var out []Change
	for p, content := range b {
		old, ok := a[p]
		switch {
		case !ok:
			out = append(out, Change{p, "added"})
		case old != content:
			out = append(out, Change{p, "modified"})
		}
	}
	for p := range a {
		if _, ok := b[p]; !ok {
			out = append(out, Change{p, "deleted"})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func snapshot(dir string) (map[string]string, error) {
	files := map[string]string{}
	if dir == "" {
		return files, nil
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		top := strings.SplitN(rel, "/", 2)[0]
		if runnerFiles[top] || strings.HasPrefix(top, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(path)
		files[rel] = string(b)
		return err
	})
	return files, err
}

// functions are the expression functions a checks file gets beyond expr's built-ins.
var functions = []expr.Option{
	// set(map, key, value) returns a copy of map with key set: how a check adds hidden tests to
	// an answer before sending it on.
	expr.Function("set", func(p ...any) (any, error) {
		m, ok := p[0].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("set: %T is not a map", p[0])
		}
		k, ok := p[1].(string)
		if !ok {
			return nil, fmt.Errorf("set: the key must be a string")
		}
		out := make(map[string]any, len(m)+1)
		for kk, vv := range m {
			out[kk] = vv
		}
		out[k] = p[2]
		return out, nil
	}),
}

func eval(code string, env map[string]any) (any, error) {
	// No expr.Env: types are checked as the expression runs, not guessed from the current values,
	// so `x != nil && x <= 10` works when x is nil.
	prog, err := expr.Compile(code, compileOpts()...)
	if err != nil {
		return nil, err
	}
	return expr.Run(prog, env)
}

var placeholder = regexp.MustCompile(`\{\{(.*?)\}\}`)

func interpolate(msg string, env map[string]any) string {
	return placeholder.ReplaceAllStringFunc(msg, func(m string) string {
		v, err := eval(strings.TrimSpace(m[2:len(m)-2]), env)
		if err != nil {
			return "(" + err.Error() + ")"
		}
		b, _ := json.Marshal(v)
		return string(b)
	})
}
