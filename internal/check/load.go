// Package check loads and evaluates a task's checks file (SPEC.md, section 6).
//
// A checks file is the "then" of a task: given its fixtures and a docset, when the
// participant has done the task, then these checks hold. It's an ordered list. Each check may do
// one thing (read a file, take the final message, diff against the starting state, bind a value, evaluate an
// expression, call an HTTP endpoint, run a command, or use a plugin) and binds its result to its
// id, and each may carry expectations: expressions that must be true. The first unmet expectation
// makes the answer wrong.
package check

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/expr-lang/expr"
	"gopkg.in/yaml.v3"
)

// Format is the format line every checks file declares.
const Format = "ttc-study/1"

type Expectation struct {
	That string `yaml:"that"`
	Else string `yaml:"else"` // may contain {{ expr }} placeholders, rendered as JSON
}

type HTTP struct {
	Method  string            `yaml:"method"`
	URL     string            `yaml:"url"`     // may use ${ENV_VAR}
	Headers map[string]string `yaml:"headers"` // values may use ${ENV_VAR}
	JSON    string            `yaml:"json"`    // an expression; its value is sent as JSON
	Text    string            `yaml:"text"`    // an expression; its value (a string) is sent as is
}

// Check is one entry of a checks file, after includes are resolved.
type Check struct {
	ID          string
	Description string

	// The action: at most one is set.
	Read     string
	Message  string // "final"
	Diff     string // "start"
	Value    any
	HasValue bool
	Let      string
	HTTP     *HTTP
	Exec     []string
	Uses     string
	With     map[string]any

	Parse    string // for read, message and exec: json, hujson, yaml or text
	Stdin    string // for exec: an expression whose value is the command's input
	Required bool   // for read, message and diff: finding nothing means the participant made no attempt
	Expect   []Expectation

	File   string // the checks file this came from
	plugin *Plugin
}

// Suite is a task's checks, in order, with includes spliced in.
type Suite struct {
	Path        string
	Description string
	Checks      []*Check
}

// item is one entry as written.
type item struct {
	ID          string         `yaml:"id"`
	Description string         `yaml:"description"`
	Include     string         `yaml:"include"`
	Read        string         `yaml:"read"`
	Message     string         `yaml:"message"`
	Diff        string         `yaml:"diff"`
	Value       yaml.Node      `yaml:"value"`
	Let         string         `yaml:"let"`
	HTTP        *HTTP          `yaml:"http"`
	Exec        []string       `yaml:"exec"`
	Uses        string         `yaml:"uses"`
	With        map[string]any `yaml:"with"`
	Parse       string         `yaml:"parse"`
	Stdin       string         `yaml:"stdin"`
	Required    bool           `yaml:"required"`
	Expect      []Expectation  `yaml:"expect"`
}

type file struct {
	Format      string `yaml:"format"`
	Description string `yaml:"description"`
	Checks      []item `yaml:"checks"`
}

var idPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// Load reads a checks file, splicing in included files, and validates every check: expressions
// compile, plugins exist and accept their options, ids are unique. root is the product directory:
// every file involved must be inside it, and plugins are found in root/plugins/<name>/.
func Load(path, root string) (*Suite, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	s := &Suite{Path: abs}
	if err := load(s, abs, root, nil, true); err != nil {
		return nil, err
	}
	if err := s.validate(root); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func load(s *Suite, abs, root string, seen []string, top bool) error {
	if rel, err := filepath.Rel(root, abs); err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return fmt.Errorf("%s is outside the product directory", abs)
	}
	for _, p := range seen {
		if p == abs {
			return fmt.Errorf("%s includes itself, through %s", abs, strings.Join(seen, " -> "))
		}
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return fmt.Errorf("%s: %w", abs, err)
	}
	if f.Format != Format {
		return fmt.Errorf("%s: format must be %q, not %q", abs, Format, f.Format)
	}
	if len(f.Checks) == 0 {
		return fmt.Errorf("%s: no checks", abs)
	}
	if top {
		s.Description = f.Description
	}
	for i, it := range f.Checks {
		if it.Include != "" {
			if it.ID != "" || it.Read != "" || it.Let != "" || len(it.Expect) > 0 || it.HTTP != nil || it.Uses != "" {
				return fmt.Errorf("%s: check %d: include stands alone", abs, i+1)
			}
			if err := load(s, filepath.Join(filepath.Dir(abs), it.Include), root, append(seen, abs), false); err != nil {
				return err
			}
			continue
		}
		c := &Check{ID: it.ID, Description: it.Description, Read: it.Read, Message: it.Message, Diff: it.Diff,
			Let: it.Let, HTTP: it.HTTP, Exec: it.Exec, Uses: it.Uses, With: it.With, Parse: it.Parse,
			Stdin: it.Stdin, Required: it.Required, Expect: it.Expect, File: abs}
		if it.Value.Kind != 0 {
			c.HasValue = true
			if err := it.Value.Decode(&c.Value); err != nil {
				return fmt.Errorf("%s: check %d: value: %w", abs, i+1, err)
			}
			c.Value = numbers(c.Value)
		}
		s.Checks = append(s.Checks, c)
	}
	return nil
}

// Action names the check's action, or "" for a check that only has expectations.
func (c *Check) Action() string {
	var acts []string
	for _, a := range []struct {
		name string
		set  bool
	}{{"read", c.Read != ""}, {"message", c.Message != ""}, {"diff", c.Diff != ""}, {"value", c.HasValue},
		{"let", c.Let != ""}, {"http", c.HTTP != nil}, {"exec", len(c.Exec) > 0}, {"uses", c.Uses != ""}} {
		if a.set {
			acts = append(acts, a.name)
		}
	}
	if len(acts) == 1 {
		return acts[0]
	}
	return strings.Join(acts, "+")
}

// Name is how messages refer to the check: its id, or its position.
func (c *Check) Name(i int) string {
	if c.ID != "" {
		return c.ID
	}
	return fmt.Sprintf("check %d", i+1)
}

func compileOpts() []expr.Option {
	return append([]expr.Option{expr.AllowUndefinedVariables()}, functions...)
}

func (s *Suite) validate(root string) error {
	var errs []string
	seen := map[string]bool{}
	for i, c := range s.Checks {
		fail := func(format string, a ...any) {
			errs = append(errs, fmt.Sprintf("%s (%s): ", c.Name(i), filepath.Base(c.File))+fmt.Sprintf(format, a...))
		}
		compile := func(what, code string) {
			if _, err := expr.Compile(code, compileOpts()...); err != nil {
				fail("%s: %v", what, err)
			}
		}
		act := c.Action()
		if strings.Contains(act, "+") {
			fail("has more than one action (%s)", act)
			continue
		}
		switch {
		case act != "" && c.ID == "":
			fail("a check with an action needs an id, to name its result")
		case c.ID != "" && !idPattern.MatchString(c.ID):
			fail("id must match %s", idPattern)
		case c.ID != "" && seen[c.ID]:
			fail("id is used twice")
		}
		seen[c.ID] = true
		if act == "" && len(c.Expect) == 0 {
			fail("does nothing: no action and no expectations")
		}
		switch act {
		case "read":
			if filepath.IsAbs(c.Read) || strings.HasPrefix(filepath.Clean(c.Read), "..") {
				fail("read must be a path inside the working directory")
			}
		case "message":
			if c.Message != "final" {
				fail(`message must be "final"`)
			}
		case "diff":
			if c.Diff != "start" {
				fail(`diff must be "start"`)
			}
		case "let":
			compile("let", c.Let)
		case "http":
			h := c.HTTP
			if h.URL == "" {
				fail("http needs a url")
			}
			if h.JSON != "" && h.Text != "" {
				fail("http sends json or text, not both")
			}
			if h.JSON != "" {
				compile("http json", h.JSON)
			}
			if h.Text != "" {
				compile("http text", h.Text)
			}
		case "uses":
			p, err := loadPlugin(root, c.Uses)
			if err != nil {
				fail("%v", err)
				break
			}
			c.plugin = p
			for k := range c.With {
				if !p.accepts(k) {
					fail("plugin %s has no option %q (it accepts: %s)", c.Uses, k, strings.Join(p.Options, ", "))
				}
			}
		}
		if c.Parse != "" {
			if act != "read" && act != "message" && act != "exec" {
				fail("parse applies only to read, message and exec")
			}
			if !strings.Contains(" json hujson yaml text ", " "+c.Parse+" ") {
				fail("parse must be json, hujson, yaml or text")
			}
		}
		if c.Stdin != "" {
			if act != "exec" {
				fail("stdin applies only to exec")
			}
			compile("stdin", c.Stdin)
		}
		if c.Required && act != "read" && act != "message" && act != "diff" {
			fail("required applies only to read, message and diff")
		}
		if c.With != nil && act != "uses" {
			fail("with applies only to uses")
		}
		for j, e := range c.Expect {
			if strings.TrimSpace(e.That) == "" || strings.TrimSpace(e.Else) == "" {
				fail("expectation %d needs both that and else", j+1)
				continue
			}
			compile(fmt.Sprintf("expectation %d", j+1), e.That)
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n    "))
	}
	return nil
}

var envRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Preflight reports anything that would make every evaluation fail regardless of the answer, such
// as a missing environment variable, so a study stops before spending any runs.
func (s *Suite) Preflight() error {
	for i, c := range s.Checks {
		if c.HTTP == nil {
			continue
		}
		refs := c.HTTP.URL
		for _, v := range c.HTTP.Headers {
			refs += " " + v
		}
		for _, m := range envRef.FindAllStringSubmatch(refs, -1) {
			if os.Getenv(m[1]) == "" {
				return fmt.Errorf("%s needs %s set in the environment", c.Name(i), m[1])
			}
		}
	}
	return nil
}
