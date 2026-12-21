// Package product loads a product.md: the single source of truth for a study, written as a
// literate Markdown document (see parse.go for the format). It declares the whole chain from the
// 2018 method, product -> customers -> use cases (each with its outcome) -> tasks -> checks, plus
// each task's fixtures and the docsets the study runs against.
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

type Product struct {
	ID          string
	Name        string
	Description string
	Docsets     []Docset
	Proctor     string // the proctor's system prompt, for every task
	CheckBases  map[string]check.Spec
	Customers   []Customer

	Dir string
}

type Docset struct {
	Name        string
	Description string
}

type Customer struct {
	ID          string
	Name        string
	Description string
	UseCases    []UseCase
}

type UseCase struct {
	ID          string
	Description string
	Outcome     string
	Tasks       []Task
}

type Task struct {
	ID        string
	Role      string // free text, e.g. "new feature" or "control"; used to group results
	Summary   string
	Prompt    string    // what the reader sees, as task.md
	Workspace string // directory of files the reader starts with
	Answer    string    // the file the reader writes its answer to
	Proctor   string   // overrides the product's proctor prompt
	Check     check.Spec
	Fixtures  []Fixture
	Notes     string // the answer key; never shown to the reader or proctor

	Customer *Customer
	UseCase  *UseCase
}

// Fixture is a file the task's check must grade a known way: the starting point and near misses
// must fail, and the solution must pass. A check that passes everything measures nothing.
type Fixture struct {
	File   string
	Expect string // pass or fail
	Why    string
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Load reads and validates products/<id>/product.md under root. The product's id is its
// directory's name.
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
	seen := map[string]bool{}
	for ci := range p.Customers {
		c := &p.Customers[ci]
		if len(c.UseCases) == 0 {
			fail("customer %q has no use cases", c.ID)
		}
		for ui := range c.UseCases {
			u := &c.UseCases[ui]
			if u.Outcome == "" {
				fail("use case %q has no outcome", u.ID)
			}
			if len(u.Tasks) == 0 {
				fail("use case %q has no tasks", u.ID)
			}
			for ti := range u.Tasks {
				t := &u.Tasks[ti]
				t.Customer, t.UseCase = c, u
				switch {
				case !idPattern.MatchString(t.ID):
					fail("task id %q: use lowercase letters, digits and dashes", t.ID)
				case seen[t.ID]:
					fail("task id %q is used twice", t.ID)
				}
				seen[t.ID] = true
				if strings.TrimSpace(t.Prompt) == "" {
					fail("task %q has no prompt", t.ID)
				}
				if t.Answer == "" {
					fail("task %q doesn't say which file the answer goes in", t.ID)
				}
				if t.Workspace != "" {
					if st, err := os.Stat(p.Path(t.Workspace)); err != nil || !st.IsDir() {
						fail("task %q: workspace %s is not a directory", t.ID, t.Workspace)
					}
				}
				if t.Check.Extends != "" {
					base, ok := p.CheckBases[t.Check.Extends]
					if !ok {
						fail("task %q extends unknown check base %q", t.ID, t.Check.Extends)
					}
					t.Check = t.Check.Merge(base)
				}
				t.Check.Dir = p.Dir
				if err := t.Check.Validate(); err != nil {
					fail("task %q: %v", t.ID, err)
				}
				for _, f := range t.Fixtures {
					if f.Expect != "pass" && f.Expect != "fail" {
						fail("task %q: fixture %s must expect pass or fail", t.ID, f.File)
					}
					if _, err := os.Stat(p.Path(f.File)); err != nil {
						fail("task %q: fixture %s doesn't exist", t.ID, f.File)
					}
				}
			}
		}
	}
	for _, d := range p.Docsets {
		if !idPattern.MatchString(d.Name) {
			fail("docset name %q: use lowercase letters, digits and dashes", d.Name)
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n  "))
	}
	return nil
}

// Path resolves a path relative to the product's directory.
func (p *Product) Path(rel string) string { return filepath.Join(p.Dir, rel) }

// Tasks lists every task in declaration order.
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
// directory of documentation; how it was made (mirrored, edited, written by hand) is outside the
// harness. An empty directory is a valid docset: the reader gets no docs at all.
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
