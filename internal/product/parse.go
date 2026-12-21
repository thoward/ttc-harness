package product

// The product.md format: a literate document. People read it top to bottom; the harness reads
// only its structure and ignores the prose.
//
// Headings make the hierarchy. A heading's level doesn't matter, only its label and order, and a
// heading closes every open section at its level or deeper:
//
//	# Product: <name>
//	## Docsets                   bullets: - **<name>**: <description>
//	## Proctor                   a ```prompt block: the proctor's system prompt for every task
//	## Check base: <name>        a shared check that tasks can extend (blocks as in a task's Check)
//	## Customer: <name> {#id}
//	### Use case: <name> {#id}   bullet: - **Outcome:** <the outcome this use case produces>
//	#### Task: <id>              bullets: - **Role:**, - **Workspace:**, - **Answer:**
//	                             a ```prompt block: exactly what the reader is given as task.md
//	##### Check                  bullets: - **Extends:**, - **Parse:**, - **Pass message:**
//	                             blocks: ```let <name>, ```rule fail="<message>", ```append <key>,
//	                             ```http (a JSON object), ```exec (a JSON array: the command)
//	##### Fixtures               bullets: - pass|fail `<path>`: <why>
//	##### Proctor                a ```prompt block overriding the product's proctor for this task
//
// Any other heading, paragraph or code block is prose. Use a longer fence (````) for a block
// whose content contains ``` itself.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/thoward/ttc-harness/internal/check"
)

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*$`)
	labelRe   = regexp.MustCompile(`^([A-Za-z][A-Za-z ]*?):\s*(.*?)(?:\s*\{#([a-z0-9-]+)\})?$`)
	fenceRe   = regexp.MustCompile("^(`{3,}|~{3,})\\s*(.*)$")
	metaRe    = regexp.MustCompile(`^[-*]\s+\*\*([A-Za-z ]+):\*\*\s*(.*)$`)
	docsetRe  = regexp.MustCompile(`^[-*]\s+\*\*([^*]+)\*\*:?\s*(.*)$`)
	fixtureRe = regexp.MustCompile("^[-*]\\s+(pass|fail)\\s+`([^`]+)`\\s*[:—–-]?\\s*(.*)$")
	attrRe    = regexp.MustCompile(`([a-z]+)="((?:[^"\\]|\\.)*)"`)
)

type section struct {
	level int
	kind  string // product, docsets, proctor, checkbase, customer, usecase, task, check, fixtures, taskproctor, prose
	name  string
}

type parser struct {
	p        *Product
	stack    []section
	customer *Customer
	usecase  *UseCase
	task     *Task
	base     *check.Spec
	errs     []string
	line     int
}

func (ps *parser) fail(format string, a ...any) {
	ps.errs = append(ps.errs, fmt.Sprintf("line %d: ", ps.line)+fmt.Sprintf(format, a...))
}

func (ps *parser) current() section {
	if len(ps.stack) == 0 {
		return section{}
	}
	return ps.stack[len(ps.stack)-1]
}

// within reports the innermost structural section, skipping prose headings.
func (ps *parser) within() section {
	for i := len(ps.stack) - 1; i >= 0; i-- {
		if ps.stack[i].kind != "prose" {
			return ps.stack[i]
		}
	}
	return section{}
}

func parse(src string) (*Product, error) {
	ps := &parser{p: &Product{CheckBases: map[string]check.Spec{}}}
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	var fence, info string
	var body []string
	// A bullet can wrap onto indented lines that follow it; it's handled once it ends.
	pending := ""
	flush := func() {
		if pending != "" {
			ps.bullet(pending)
			pending = ""
		}
	}
	for sc.Scan() {
		ps.line++
		line := sc.Text()
		if fence == "" && pending != "" {
			if strings.TrimSpace(line) != "" && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) &&
				!strings.HasPrefix(strings.TrimSpace(line), "- ") {
				pending += " " + strings.TrimSpace(line)
				continue
			}
			flush()
		}
		if fence != "" {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				ps.block(info, strings.Join(body, "\n")+"\n")
				fence, body = "", nil
				continue
			}
			body = append(body, line)
			continue
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			fence, info = m[1], strings.TrimSpace(m[2])
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			ps.heading(len(m[1]), m[2])
			continue
		}
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
			pending = t
		}
	}
	flush()
	if fence != "" {
		ps.fail("a code block is never closed")
	}
	if ps.p.Name == "" {
		ps.errs = append(ps.errs, "no '# Product: <name>' heading")
	}
	if len(ps.errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(ps.errs, "\n  "))
	}
	return ps.p, nil
}

func (ps *parser) heading(level int, text string) {
	for len(ps.stack) > 0 && ps.current().level >= level {
		ps.stack = ps.stack[:len(ps.stack)-1]
	}
	s := section{level: level, kind: "prose"}
	label, value, id := "", text, ""
	if m := labelRe.FindStringSubmatch(text); m != nil {
		label, value, id = strings.ToLower(m[1]), m[2], m[3]
	} else if m := regexp.MustCompile(`^(.*?)\s*\{#([a-z0-9-]+)\}$`).FindStringSubmatch(text); m != nil {
		value, id = m[1], m[2]
	}
	if id == "" {
		id = slug(value)
	}
	parent := ps.within().kind
	switch {
	case label == "product" && len(ps.stack) == 0:
		s.kind, ps.p.Name = "product", value
	case strings.EqualFold(text, "Docsets") && parent == "product":
		s.kind = "docsets"
	case strings.EqualFold(text, "Proctor") && parent == "product":
		s.kind = "proctor"
	case strings.EqualFold(text, "Proctor") && parent == "task":
		s.kind = "taskproctor"
	case label == "check base" && parent == "product":
		s.kind, s.name = "checkbase", value
		ps.p.CheckBases[value] = check.Spec{}
	case label == "customer" && parent == "product":
		s.kind = "customer"
		ps.p.Customers = append(ps.p.Customers, Customer{ID: id, Name: value})
		ps.customer = &ps.p.Customers[len(ps.p.Customers)-1]
	case label == "use case" && parent == "customer":
		s.kind = "usecase"
		ps.customer.UseCases = append(ps.customer.UseCases, UseCase{ID: id, Description: value})
		ps.usecase = &ps.customer.UseCases[len(ps.customer.UseCases)-1]
	case label == "task" && parent == "usecase":
		s.kind = "task"
		ps.usecase.Tasks = append(ps.usecase.Tasks, Task{ID: value})
		ps.task = &ps.usecase.Tasks[len(ps.usecase.Tasks)-1]
	case strings.EqualFold(text, "Check") && parent == "task":
		s.kind = "check"
	case strings.EqualFold(text, "Fixtures") && parent == "task":
		s.kind = "fixtures"
	case label == "customer" || label == "use case" || label == "task" || label == "check base" || label == "product":
		ps.fail("%q is out of place: it must sit under a %s", text,
			map[string]string{"customer": "product", "use case": "customer", "task": "use case", "check base": "product", "product": "nothing (it's the top)"}[label])
	}
	ps.stack = append(ps.stack, s)
}

// spec is the check being built in the current section, if any.
func (ps *parser) spec() *check.Spec {
	switch s := ps.within(); s.kind {
	case "check":
		return &ps.task.Check
	case "checkbase":
		b := ps.p.CheckBases[s.name]
		ps.base = &b
		return ps.base
	}
	return nil
}

func (ps *parser) saveBase() {
	if s := ps.within(); s.kind == "checkbase" && ps.base != nil {
		ps.p.CheckBases[s.name] = *ps.base
		ps.base = nil
	}
}

func (ps *parser) bullet(line string) {
	where := ps.within().kind
	if where == "docsets" {
		if m := docsetRe.FindStringSubmatch(line); m != nil {
			ps.p.Docsets = append(ps.p.Docsets, Docset{Name: m[1], Description: m[2]})
		}
		return
	}
	if where == "fixtures" {
		if m := fixtureRe.FindStringSubmatch(line); m != nil {
			ps.task.Fixtures = append(ps.task.Fixtures, Fixture{Expect: m[1], File: m[2], Why: m[3]})
		} else if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			ps.fail("a fixture bullet reads: - pass|fail `path`: why")
		}
		return
	}
	m := metaRe.FindStringSubmatch(line)
	if m == nil {
		return
	}
	key, val := strings.ToLower(m[1]), strings.Trim(strings.TrimSpace(m[2]), "`")
	switch {
	case where == "usecase" && key == "outcome":
		ps.usecase.Outcome = m[2]
	case where == "task" && key == "role":
		ps.task.Role = val
	case where == "task" && key == "workspace":
		ps.task.Workspace = val
	case where == "task" && key == "answer":
		ps.task.Answer = val
	case where == "task" && key == "summary":
		ps.task.Summary = m[2]
	case (where == "check" || where == "checkbase") && key == "extends":
		ps.spec().Extends = val
		ps.saveBase()
	case (where == "check" || where == "checkbase") && key == "parse":
		ps.spec().Parse = val
		ps.saveBase()
	case (where == "check" || where == "checkbase") && key == "pass message":
		ps.spec().PassMessage = m[2]
		ps.saveBase()
	}
}

func (ps *parser) block(info, body string) {
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return // an unlabelled code block is prose
	}
	kind, where := fields[0], ps.within().kind
	attrs := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(info, -1) {
		attrs[m[1]] = strings.ReplaceAll(m[2], `\"`, `"`)
	}
	switch {
	case kind == "prompt" && where == "task":
		ps.task.Prompt = body
	case kind == "prompt" && where == "taskproctor":
		ps.task.Proctor = body
	case kind == "prompt" && where == "proctor":
		ps.p.Proctor = body
	case kind == "prompt":
		ps.fail("a prompt block belongs under a Task, the product's Proctor or a task's Proctor")
	case where == "check" || where == "checkbase":
		s := ps.spec()
		switch kind {
		case "let":
			if len(fields) < 2 {
				ps.fail("a let block needs a name: ```let <name>")
			}
			s.Let = append(s.Let, check.Let{Name: fields[1], Expr: strings.TrimSpace(body)})
		case "rule":
			if attrs["fail"] == "" {
				ps.fail(`a rule block needs its failure message: `+"```"+`rule fail="..."`)
			}
			s.Rules = append(s.Rules, check.Rule{Expect: strings.TrimSpace(body), Fail: attrs["fail"]})
		case "append":
			var list []any
			if len(fields) < 2 || json.Unmarshal([]byte(body), &list) != nil {
				ps.fail("an append block is ```append <key> holding a JSON list")
			}
			if s.Append == nil {
				s.Append = map[string][]any{}
			}
			if len(fields) >= 2 {
				s.Append[fields[1]] = append(s.Append[fields[1]], list...)
			}
		case "http":
			var h check.HTTP
			if err := json.Unmarshal([]byte(body), &h); err != nil {
				ps.fail("an http block holds a JSON object: %v", err)
			}
			s.HTTP = &h
		case "exec":
			if err := json.Unmarshal([]byte(body), &s.Exec); err != nil {
				ps.fail("an exec block holds a JSON array: the command and its arguments")
			}
		}
		ps.saveBase()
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
