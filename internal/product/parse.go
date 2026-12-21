package product

// Parser for product documents, per SPEC.md ("Product documents"). In short:
//
//	# Product: <name>                - **Format:** ttc-study/1
//	## Docsets
//	### Docset: <name>               prose: what it is and how it was made
//	## Proctor                       one ```prompt block
//	## Customer: <name> {#id}
//	### Use case: <name> {#id}       - **Outcome:** <the outcome>
//	#### Task: <id>                  - **Answer:**  - **Check:** (one or more)  [- **Role:**  - **Workspace:**]
//	                                 one ```prompt block: exactly what the participant gets as task.md
//	##### Fixtures                   - pass|fail `<path>`: <why>
//	##### Proctor                    one ```prompt block overriding the product's, for this task
//
// Structural headings have fixed levels. Any other heading, paragraph, list item or code block is
// prose, except that a list item starting with **Something:** is a field, and fields are a closed set.

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	labelRe    = regexp.MustCompile(`^(Product|Docset|Customer|Use case|Task):\s*(.*?)(?:\s*\{#([a-z0-9-]+)\})?$`)
	fenceRe    = regexp.MustCompile("^(`{3,}|~{3,})\\s*(.*)$")
	listItemRe = regexp.MustCompile(`^[-*+]\s+(.*)$`)
	fieldRe    = regexp.MustCompile(`^\*\*([^*]+?):\*\*\s*(.*)$`)
	fixtureRe  = regexp.MustCompile("^(pass|fail)\\s+`([^`]+)`\\s*:\\s*(.*)$")
	linkRe     = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)|` + "`([^`]+)`")
)

// Where each structural heading lives: its level and the kind of section it must sit under.
var structure = map[string]struct {
	level  int
	parent string
}{
	"product":      {1, ""},
	"docsets":      {2, "product"},
	"docset":       {3, "docsets"},
	"proctor":      {2, "product"},
	"customer":     {2, "product"},
	"use case":     {3, "customer"},
	"task":         {4, "use case"},
	"fixtures":     {5, "task"},
	"task proctor": {5, "task"},
}

// The fields each section may have. Anything else that looks like a field is an error.
var fields = map[string]map[string]bool{
	"product":  {"format": true},
	"use case": {"outcome": true},
	"task":     {"role": true, "answer": true, "workspace": true, "check": true},
}

type section struct {
	level int
	kind  string // a key of structure, or "prose"
}

type parser struct {
	p        *Product
	stack    []section
	customer *Customer
	usecase  *UseCase
	task     *Task
	format   string
	prompts  map[string]int // "proctor", "task:<id>", "task proctor:<id>" -> blocks seen
	errs     []string
	line     int
}

func (ps *parser) fail(format string, a ...any) {
	ps.errs = append(ps.errs, fmt.Sprintf("line %d: ", ps.line)+fmt.Sprintf(format, a...))
}

func (ps *parser) top() section {
	if len(ps.stack) == 0 {
		return section{}
	}
	return ps.stack[len(ps.stack)-1]
}

// structural is the innermost structural section enclosing the current line.
func (ps *parser) structural() section {
	for i := len(ps.stack) - 1; i >= 0; i-- {
		if ps.stack[i].kind != "prose" {
			return ps.stack[i]
		}
	}
	return section{}
}

func parse(src string) (*Product, error) {
	ps := &parser{p: &Product{}, prompts: map[string]int{}}
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	var fence, info string
	var body []string
	fenceLine := 0
	item, itemLine := "", 0 // a list item, with any indented continuation lines
	flush := func() {
		if item != "" {
			saved := ps.line
			ps.line = itemLine
			ps.listItem(item)
			ps.line = saved
			item = ""
		}
	}
	for sc.Scan() {
		ps.line++
		line := sc.Text()
		if fence != "" {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				saved := ps.line
				ps.line = fenceLine
				ps.block(info, strings.Join(body, "\n")+"\n")
				ps.line = saved
				fence, body = "", nil
			} else {
				body = append(body, line)
			}
			continue
		}
		if item != "" && strings.TrimSpace(line) != "" && (line[0] == ' ' || line[0] == '\t') &&
			!listItemRe.MatchString(strings.TrimSpace(line)) {
			item += " " + strings.TrimSpace(line)
			continue
		}
		flush()
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			fence, info, fenceLine = m[1], strings.TrimSpace(m[2]), ps.line
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			ps.heading(len(m[1]), m[2])
			continue
		}
		if m := listItemRe.FindStringSubmatch(line); m != nil {
			item, itemLine = m[1], ps.line
		} else if t := strings.TrimSpace(line); t != "" && ps.top().kind == "docset" {
			d := &ps.p.Docsets[len(ps.p.Docsets)-1]
			d.Description = strings.TrimSpace(d.Description + " " + t)
		}
	}
	flush()
	if fence != "" {
		ps.line = fenceLine
		ps.fail("this code block is never closed")
	}
	ps.finish()
	if len(ps.errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(ps.errs, "\n  "))
	}
	return ps.p, nil
}

func (ps *parser) heading(level int, text string) {
	for len(ps.stack) > 0 && ps.top().level >= level {
		ps.stack = ps.stack[:len(ps.stack)-1]
	}
	parent := ps.structural().kind
	if len(ps.stack) == 0 && level != 1 && ps.p.Name == "" {
		ps.fail("the document must begin with '# Product: <name>'")
	}
	kind, value, id := "", "", ""
	if m := labelRe.FindStringSubmatch(text); m != nil {
		kind, value, id = strings.ToLower(m[1]), strings.TrimSpace(m[2]), m[3]
	} else {
		switch text {
		case "Docsets":
			kind = "docsets"
		case "Fixtures":
			kind = "fixtures"
		case "Proctor":
			kind = "proctor"
			if parent == "task" {
				kind = "task proctor"
			}
		}
	}
	if kind == "" {
		ps.stack = append(ps.stack, section{level, "prose"})
		return
	}
	want := structure[kind]
	if level != want.level || parent != want.parent {
		ps.fail("%q must be a level-%d heading directly under the %s", text, want.level, describe(want.parent))
		ps.stack = append(ps.stack, section{level, "prose"})
		return
	}
	if id == "" {
		id = slug(value)
	}
	switch kind {
	case "product":
		if ps.p.Name != "" {
			ps.fail("only one '# Product:' heading is allowed")
		}
		ps.p.Name = value
	case "docset":
		if !idPattern.MatchString(value) {
			ps.fail("docset name %q: use lowercase letters, digits and dashes", value)
		}
		ps.p.Docsets = append(ps.p.Docsets, Docset{Name: value})
	case "customer":
		ps.p.Customers = append(ps.p.Customers, Customer{ID: id, Name: value})
		ps.customer = &ps.p.Customers[len(ps.p.Customers)-1]
	case "use case":
		ps.customer.UseCases = append(ps.customer.UseCases, UseCase{ID: id, Description: value})
		ps.usecase = &ps.customer.UseCases[len(ps.customer.UseCases)-1]
	case "task proctor":
		ps.prompts["task proctor:"+ps.task.ID] += 0 // present: finish() requires its prompt block
	case "task":
		if !idPattern.MatchString(value) {
			ps.fail("task id %q: use lowercase letters, digits and dashes", value)
		}
		ps.usecase.Tasks = append(ps.usecase.Tasks, Task{ID: value})
		ps.task = &ps.usecase.Tasks[len(ps.usecase.Tasks)-1]
	}
	ps.stack = append(ps.stack, section{level, kind})
}

func describe(kind string) string {
	switch kind {
	case "":
		return "top of the document"
	case "use case":
		return "a '### Use case:' heading"
	default:
		return "'" + kind + "' section"
	}
}

func (ps *parser) listItem(text string) {
	s := ps.structural()
	if s.kind == "fixtures" {
		m := fixtureRe.FindStringSubmatch(text)
		if m == nil {
			ps.fail("a fixture reads: - pass|fail `<path>`: <why>")
			return
		}
		ps.task.Fixtures = append(ps.task.Fixtures, Fixture{Expect: m[1], File: m[2], Why: m[3]})
		return
	}
	m := fieldRe.FindStringSubmatch(text)
	if m == nil {
		return // prose
	}
	key, value := strings.ToLower(strings.TrimSpace(m[1])), strings.TrimSpace(m[2])
	if !fields[s.kind][key] {
		ps.fail("%q isn't a field of a %s (fields there: %s)", m[1], describe(s.kind), fieldList(s.kind))
		return
	}
	if ps.top().kind != s.kind {
		ps.fail("field %q must come before any subheading of its section", m[1])
		return
	}
	switch s.kind + "/" + key {
	case "product/format":
		ps.format = strings.Trim(value, "`")
	case "use case/outcome":
		ps.usecase.Outcome = value
	case "task/role":
		ps.task.Role = value
	case "task/answer":
		ps.task.Answer = strings.Trim(value, "`")
	case "task/workspace":
		ps.task.Workspace = linkTarget(value)
	case "task/check":
		for _, l := range linkRe.FindAllStringSubmatch(value, -1) {
			ps.task.CheckFiles = append(ps.task.CheckFiles, l[1]+l[2])
		}
		if !linkRe.MatchString(value) {
			ps.fail("a Check field lists check files as links or `paths`")
		}
	}
}

func fieldList(kind string) string {
	var out []string
	for k := range fields[kind] {
		out = append(out, k)
	}
	if len(out) == 0 {
		return "none"
	}
	return strings.Join(out, ", ")
}

func linkTarget(v string) string {
	if m := linkRe.FindStringSubmatch(v); m != nil {
		return m[1] + m[2]
	}
	return v
}

func (ps *parser) block(info, body string) {
	if strings.Fields(info + " x")[0] != "prompt" {
		return // any other code block is prose
	}
	s := ps.structural()
	if ps.top().kind != s.kind {
		ps.fail("a prompt block must come before any subheading of its section")
		return
	}
	switch s.kind {
	case "proctor":
		ps.p.Proctor = body
		ps.prompts["proctor"]++
	case "task":
		ps.task.Prompt = body
		ps.prompts["task:"+ps.task.ID]++
	case "task proctor":
		ps.task.Proctor = body
		ps.prompts["task proctor:"+ps.task.ID]++
	default:
		ps.fail("a prompt block belongs directly under '## Proctor', a '#### Task:' or a task's '##### Proctor'")
	}
}

// finish checks what can only be checked once the whole document is read.
func (ps *parser) finish() {
	ps.line = 0
	if ps.p.Name == "" {
		ps.errs = append(ps.errs, "there's no '# Product: <name>' heading")
		return
	}
	if ps.format != Format {
		ps.errs = append(ps.errs, fmt.Sprintf("the product must declare - **Format:** %s (found %q)", Format, ps.format))
	}
	for k, n := range ps.prompts {
		if n != 1 && (n > 1 || strings.HasPrefix(k, "task proctor:")) {
			ps.errs = append(ps.errs, fmt.Sprintf("%s has %d prompt blocks; it must have exactly one", k, n))
		}
	}
	names := map[string]bool{}
	for _, d := range ps.p.Docsets {
		if names[d.Name] {
			ps.errs = append(ps.errs, fmt.Sprintf("docset %q is declared twice", d.Name))
		}
		names[d.Name] = true
	}
	if len(ps.p.Docsets) == 0 {
		ps.errs = append(ps.errs, "'## Docsets' with at least one '### Docset:' is required")
	}
	if ps.prompts["proctor"] == 0 {
		ps.errs = append(ps.errs, "'## Proctor' with a prompt block is required")
	}
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
