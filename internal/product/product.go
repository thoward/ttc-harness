// Package product loads a product: its product.md, the single source of truth for a study, and
// the check files it links to. The format is defined in SPEC.md. product.md declares the chain
// from the 2018 method, product -> customers -> use cases (each with its outcome) -> tasks, and
// each task links to its input fixtures and its checks, and lists the output fixtures that prove
// those checks work.
package product

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/thoward/ttc-harness/internal/check"
)

// Format is the format every product document declares (SPEC.md).
const Format = "ttc-study/1"

type Product struct {
	ID        string // the product directory's name
	Name      string
	Docsets   []Docset
	Proctor   string // the proctor's system prompt, for every task
	Customers []Customer
	Dir       string
}

type Docset struct {
	Name        string
	Description string
}

type Customer struct {
	ID       string
	Name     string
	UseCases []UseCase
}

type UseCase struct {
	ID          string
	Description string
	Outcome     string
	Tasks       []Task
}

type Task struct {
	ID         string
	Role       string // e.g. "new feature" or "control"; results are grouped by it
	Prompt     string // exactly what the participant gets, as task.md
	Input      string // the input fixtures: the directory the participant starts with, relative to the product
	Proctor    string // overrides the product's proctor prompt
	ChecksFile string // the task's checks file, relative to the product
	Checks     *check.Suite
	Outputs    []OutputFixture

	Customer *Customer
	UseCase  *UseCase
}

// OutputFixture is an ending state with a known outcome, used to test the task's checks: a
// directory standing in for the participant's working directory at the end of a run (with its
// final message, if any, in .message). The answer key must be competent, near misses wrong, and
// the unchanged input no answer. Checks that pass everything measure nothing.
type OutputFixture struct {
	File   string // a directory, relative to the product
	Expect string // competent, wrong or no-answer
	Why    string
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Load reads and validates <root>/products/<id>/: its product.md and every check file it links to.
func Load(root, id string) (*Product, error) {
	path := filepath.Join(root, "products", id, "product.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	p, err := parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%s:\n  %w", path, err)
	}
	p.ID = id
	p.Dir, _ = filepath.Abs(filepath.Dir(path))
	if err := p.resolve(); err != nil {
		return nil, fmt.Errorf("%s:\n  %w", path, err)
	}
	return p, nil
}

func (p *Product) resolve() error {
	var errs []string
	fail := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	if len(p.Customers) == 0 {
		fail("the product has no customers")
	}
	// inTaskDir: a task's own files live in its directory, <task-id>/, next to product.md.
	inTaskDir := func(t *Task, what, rel string) bool {
		clean := filepath.ToSlash(filepath.Clean(rel))
		if !strings.HasPrefix(clean, t.ID+"/") {
			fail("task %q: %s %s must be inside %s/", t.ID, what, rel, t.ID)
			return false
		}
		return true
	}
	seen := map[string]bool{}
	for ci := range p.Customers {
		c := &p.Customers[ci]
		if len(c.UseCases) == 0 {
			fail("customer %q has no use cases", c.ID)
		}
		for ui := range c.UseCases {
			u := &c.UseCases[ui]
			if u.Outcome == "" {
				fail("use case %q has no Outcome", u.ID)
			}
			if len(u.Tasks) == 0 {
				fail("use case %q has no tasks", u.ID)
			}
			for ti := range u.Tasks {
				t := &u.Tasks[ti]
				t.Customer, t.UseCase = c, u
				if seen[t.ID] {
					fail("task id %q is used twice", t.ID)
				}
				seen[t.ID] = true
				if strings.TrimSpace(t.Prompt) == "" {
					fail("task %q has no prompt block", t.ID)
				}
				if t.Input != "" && inTaskDir(t, "input", t.Input) {
					if st, err := os.Stat(p.Path(t.Input)); err != nil || !st.IsDir() {
						fail("task %q: input %s is not a directory", t.ID, t.Input)
					}
				}
				if t.ChecksFile == "" {
					fail("task %q has no Checks field", t.ID)
				} else if inTaskDir(t, "checks file", t.ChecksFile) {
					suite, err := check.Load(p.Path(t.ChecksFile), p.Dir)
					if err != nil {
						fail("task %q: %v", t.ID, err)
					}
					t.Checks = suite
				}
				for _, f := range t.Outputs {
					if inTaskDir(t, "output fixture", f.File) {
						if st, err := os.Stat(p.Path(f.File)); err != nil || !st.IsDir() {
							fail("task %q: output fixture %s isn't a directory", t.ID, f.File)
						}
					}
				}
			}
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n  "))
	}
	return nil
}

// Path resolves a path relative to the product's directory.
func (p *Product) Path(rel string) string { return filepath.Join(p.Dir, rel) }

// Tasks lists every task in document order.
func (p *Product) Tasks() []*Task {
	var out []*Task
	for ci := range p.Customers {
		for ui := range p.Customers[ci].UseCases {
			for ti := range p.Customers[ci].UseCases[ui].Tasks {
				out = append(out, &p.Customers[ci].UseCases[ui].Tasks[ti])
			}
		}
	}
	return out
}

func (p *Product) Task(id string) (*Task, error) {
	for _, t := range p.Tasks() {
		if t.ID == id {
			return t, nil
		}
	}
	return nil, fmt.Errorf("product %s has no task %q", p.ID, id)
}

// DocsetDir is where a docset's files live: products/<id>/docsets/<name>/. A docset is just a
// directory of documentation; how it was made is outside the harness. An empty directory is a
// valid docset: the participant gets no docs at all.
func (p *Product) DocsetDir(name string) (string, error) {
	declared := false
	for _, d := range p.Docsets {
		declared = declared || d.Name == name
	}
	if !declared {
		return "", fmt.Errorf("docset %q isn't declared in product.md", name)
	}
	dir := p.Path(filepath.Join("docsets", name))
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", fmt.Errorf("docset %q has no directory at %s", name, dir)
	}
	return dir, nil
}

func (p *Product) ProctorPrompt(t *Task) string {
	if strings.TrimSpace(t.Proctor) != "" {
		return t.Proctor
	}
	return p.Proctor
}

// Preflight reports anything that would make every evaluation of this task fail regardless of the
// answer, such as a missing environment variable.
func (t *Task) Preflight() error { return t.Checks.Preflight() }

// InputDir is the absolute path of the task's input fixtures, or "" if it has none.
func (p *Product) InputDir(t *Task) string {
	if t.Input == "" {
		return ""
	}
	return p.Path(t.Input)
}

// Evaluate runs the task's checks against an end state.
func (t *Task) Evaluate(ctx check.Context) (check.Verdict, error) { return t.Checks.Evaluate(ctx) }

// EvaluateFixture runs the task's checks against an output fixture (an ending-state directory).
func (p *Product) EvaluateFixture(t *Task, dir string) (check.Verdict, error) {
	msg, _ := os.ReadFile(filepath.Join(dir, ".message"))
	return t.Evaluate(check.Context{Dir: dir, Start: p.InputDir(t), Message: string(msg)})
}
