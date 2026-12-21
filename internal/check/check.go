// Package check grades a participant's answer against a check file (see SPEC.md, "Check files").
//
// A check runs these stages in order, stopping at the first failure:
//
//  1. parse:  read the answer as "json", "hujson" (comments and trailing commas allowed) or "text".
//  2. let:    named expressions, evaluated in order, that later expressions can use.
//  3. rules:  expressions that must be true. Each has the message to report if it isn't.
//  4. append: lists added to the answer's top-level arrays before it's sent anywhere (hidden tests,
//     for example), so the participant never sees them.
//  5. http:   send the answer to a live validator, and judge its response with an expression.
//
// Or, for anything the built-ins can't express, exec runs a command (from the check file's
// directory) with the answer's path as its last argument: exit code 0 passes, 1 fails, anything
// else is an error, and the first line of output is the message.
//
// Expressions use github.com/expr-lang/expr. The parsed answer is `answer`; an http pass
// expression also sees `status` (int), `body` (parsed JSON, or nil) and `text` (raw body).
package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/thoward/ttc-harness/internal/hujson"
)

type Let struct {
	Name string
	Expr string
}

type Rule struct {
	Expect string `yaml:"expect"`
	Fail   string `yaml:"fail"` // may contain {{ expr }} placeholders
}

type HTTP struct {
	Method  string            `yaml:"method"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"` // values may use ${ENV_VAR}
	Pass    string            `yaml:"pass"`
	Fail    string            `yaml:"fail"`
}

type Spec struct {
	Name        string // the check file's name without .yaml
	Path        string // the check file
	Description string
	Parse       string
	Let         []Let
	Rules       []Rule
	Append      map[string][]any
	HTTP        *HTTP
	Exec        []string
	PassMessage string
	Dir         string // where exec runs: the check file's directory
}

type Result struct {
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// merge returns s layered on top of base: base's let, rules and append come first; s's parse,
// http, exec and pass message replace base's when s sets them.
func (s Spec) merge(base Spec) Spec {
	m := base
	m.Name, m.Path, m.Description, m.Dir = s.Name, s.Path, s.Description, s.Dir
	if s.Parse != "" {
		m.Parse = s.Parse
	}
	m.Let = append(append([]Let{}, base.Let...), s.Let...)
	m.Rules = append(append([]Rule{}, base.Rules...), s.Rules...)
	m.Append = map[string][]any{}
	for k, v := range base.Append {
		m.Append[k] = append([]any{}, v...)
	}
	for k, v := range s.Append {
		m.Append[k] = append(m.Append[k], v...)
	}
	if s.HTTP != nil {
		m.HTTP = s.HTTP
	}
	if len(s.Exec) > 0 {
		m.Exec = s.Exec
	}
	if s.PassMessage != "" {
		m.PassMessage = s.PassMessage
	}
	return m
}

// validate compiles every expression, so a typo fails before any run is spent.
func (s Spec) validate() error {
	if len(s.Exec) > 0 {
		if len(s.Rules) > 0 || len(s.Let) > 0 || s.HTTP != nil || len(s.Append) > 0 {
			return errors.New("exec can't be combined with let, rules, append or http")
		}
		return nil
	}
	switch s.Parse {
	case "json", "hujson", "text":
	default:
		return fmt.Errorf("parse must be json, hujson or text, not %q", s.Parse)
	}
	if len(s.Rules) == 0 && s.HTTP == nil {
		return errors.New("the check has no rules, no http and no exec: it would pass anything")
	}
	var errs []string
	compile := func(where, code string) {
		if _, err := expr.Compile(code, expr.AllowUndefinedVariables()); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", where, err))
		}
	}
	for _, l := range s.Let {
		compile("let "+l.Name, l.Expr)
	}
	for i, r := range s.Rules {
		if strings.TrimSpace(r.Expect) == "" || strings.TrimSpace(r.Fail) == "" {
			errs = append(errs, fmt.Sprintf("rule %d needs both expect and fail", i+1))
			continue
		}
		compile(fmt.Sprintf("rule %d", i+1), r.Expect)
	}
	if s.HTTP != nil {
		if s.HTTP.URL == "" || s.HTTP.Pass == "" {
			errs = append(errs, "http needs a url and a pass expression")
		} else {
			compile("http pass", s.HTTP.Pass)
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

var envRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Preflight reports anything that would make every check fail regardless of the answer, such as
// a missing environment variable, so a study can stop before spending any runs.
func (s *Spec) Preflight() error {
	if s.HTTP == nil {
		return nil
	}
	for _, v := range s.HTTP.Headers {
		for _, m := range envRef.FindAllStringSubmatch(v, -1) {
			if os.Getenv(m[1]) == "" {
				return fmt.Errorf("the check needs %s set in the environment", m[1])
			}
		}
	}
	return nil
}

// Grade checks the answer at answerPath. An error means the check itself couldn't run (a
// network failure, a broken expression), as opposed to the answer failing it.
func (s *Spec) Grade(answerPath string) (Result, error) {
	if len(s.Exec) > 0 {
		return s.gradeExec(answerPath)
	}
	raw, err := os.ReadFile(answerPath)
	if err != nil {
		return Result{false, "no answer was produced"}, nil
	}
	var answer any
	switch s.Parse {
	case "text":
		answer = string(raw)
	case "json", "hujson", "":
		if s.Parse == "hujson" {
			if raw, err = hujson.Standardize(raw); err != nil {
				return Result{false, "the answer does not parse: " + err.Error()}, nil
			}
		}
		if err := json.Unmarshal(raw, &answer); err != nil {
			return Result{false, "the answer does not parse: " + err.Error()}, nil
		}
	default:
		return Result{}, fmt.Errorf("unknown parse mode %q", s.Parse)
	}

	env := map[string]any{"answer": answer}
	for _, l := range s.Let {
		v, err := eval(l.Expr, env)
		if err != nil { // an answer of the wrong shape fails; a broken expression shows up in test-checks
			return Result{false, fmt.Sprintf("couldn't evaluate %s against this answer: %v", l.Name, err)}, nil
		}
		env[l.Name] = v
	}
	for _, r := range s.Rules {
		v, err := eval(r.Expect, env)
		if err != nil {
			return Result{false, fmt.Sprintf("%s (couldn't evaluate the rule against this answer: %v)", interpolate(r.Fail, env), err)}, nil
		}
		if ok, isBool := v.(bool); !isBool || !ok {
			return Result{false, interpolate(r.Fail, env)}, nil
		}
	}

	if len(s.Append) > 0 {
		obj, ok := answer.(map[string]any)
		if !ok {
			return Result{false, "the answer is not a JSON object"}, nil
		}
		for k, extra := range s.Append {
			existing, _ := obj[k].([]any)
			obj[k] = append(append([]any{}, existing...), extra...)
		}
	}

	if s.HTTP != nil {
		return s.gradeHTTP(answer)
	}
	msg := s.PassMessage
	if msg == "" {
		msg = "all rules pass"
	}
	return Result{true, msg}, nil
}

func (s *Spec) gradeHTTP(answer any) (Result, error) {
	h := s.HTTP
	body, _ := json.Marshal(answer)
	method := h.Method
	if method == "" {
		method = http.MethodPost
	}
	var resp *http.Response
	var err error
	for attempt := 0; attempt < 4; attempt++ { // a dropped connection is retried; an answer is not
		req, rerr := http.NewRequest(method, h.URL, bytes.NewReader(body))
		if rerr != nil {
			return Result{}, rerr
		}
		req.Header.Set("Content-Type", "application/json")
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
		return Result{}, fmt.Errorf("http check: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var parsed any
	if len(bytes.TrimSpace(raw)) > 0 {
		_ = json.Unmarshal(raw, &parsed)
	}
	env := map[string]any{"answer": answer, "status": resp.StatusCode, "body": parsed, "text": string(raw)}
	v, err := eval(h.Pass, env)
	if err != nil {
		return Result{}, fmt.Errorf("http pass expression: %w", err)
	}
	if ok, _ := v.(bool); ok {
		msg := s.PassMessage
		if msg == "" {
			msg = "the validator accepted the answer"
		}
		return Result{true, msg}, nil
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > 2000 {
		text = text[:2000]
	}
	fail := h.Fail
	if fail == "" {
		fail = "the validator rejected the answer"
	}
	return Result{false, fmt.Sprintf("%s: HTTP %d %s", fail, resp.StatusCode, text)}, nil
}

func (s *Spec) gradeExec(answerPath string) (Result, error) {
	abs, err := filepath.Abs(answerPath)
	if err != nil {
		return Result{}, err
	}
	args := append(append([]string{}, s.Exec[1:]...), abs)
	cmd := exec.Command(s.Exec[0], args...)
	cmd.Dir = s.Dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	msg := strings.SplitN(strings.TrimSpace(out.String()), "\n", 2)[0]
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return Result{true, msg}, nil
	case errors.As(err, &exitErr) && exitErr.ExitCode() == 1:
		return Result{false, msg}, nil
	default:
		return Result{}, fmt.Errorf("exec check %v: %v: %s", s.Exec, err, msg)
	}
}

func eval(code string, env map[string]any) (any, error) {
	prog, err := expr.Compile(code, expr.Env(env))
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
