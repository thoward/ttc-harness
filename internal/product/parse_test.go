package product

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "# Product: Widgets\n\n- **Format:** ttc-study/1\n\nProse is ignored.\n\n" +
	"- **New feature** tasks: a prose bullet, since its colon is outside the bold.\n\n" +
	"## Docsets\n\n### Docset: 2027-01-05\n\nThe docs site,\nmirrored.\n\n### Docset: none\n\n" +
	"## Proctor\n\n```prompt\nBe an expert.\n```\n\n" +
	"## Customer: A builder {#builder}\n\n### Use case: Build a widget {#build}\n\n" +
	"- **Outcome:** A widget exists,\n  and it works.\n\n" +
	"#### Task: make-widget\n\n- **Role:** control\n" +
	"- **Checks:** [checks](make-widget/checks.yaml)\n- **Fixtures:** `make-widget/fixtures/`\n\nNotes for people.\n\n" +
	"````prompt\nMake a widget. Example:\n```json\n{\"size\": 3}\n```\n````\n\n" +
	"```json\n{\"this\": \"is prose\"}\n```\n\n##### Notes\n\n- a prose list\n"

const sizeCheck = `format: ttc-study/1
checks:
  - include: ../checks/object.yaml
  - id: size
    let: widget.size ?? 0
    expect:
      - that: size == 3
        else: 'size is {{ size }}, not 3'
`

const baseCheck = `format: ttc-study/1
checks:
  - id: widget
    read: widget.json
    parse: json
    expect:
      - that: type(widget) == "map"
        else: not an object
`

func TestParse(t *testing.T) {
	p, err := parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Widgets" || strings.TrimSpace(p.Proctor) != "Be an expert." {
		t.Fatalf("product: %q %q", p.Name, p.Proctor)
	}
	if len(p.Docsets) != 2 || p.Docsets[0].Description != "The docs site, mirrored." {
		t.Fatalf("docsets: %#v", p.Docsets)
	}
	u := p.Customers[0].UseCases[0]
	if p.Customers[0].ID != "builder" || u.ID != "build" || u.Outcome != "A widget exists, and it works." {
		t.Fatalf("customer/use case: %#v", p.Customers[0])
	}
	task := u.Tasks[0]
	if task.ID != "make-widget" || task.Role != "control" || task.ChecksFile != "make-widget/checks.yaml" ||
		task.Fixtures != "make-widget/fixtures/" {
		t.Fatalf("task: %#v", task)
	}
	if !strings.Contains(task.Prompt, "```json") {
		t.Fatalf("a longer fence should keep the inner one: %q", task.Prompt)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAndGrade(t *testing.T) {
	dir := t.TempDir()
	prod := filepath.Join(dir, "products", "widgets")
	write(t, filepath.Join(prod, "product.md"), sample)
	write(t, filepath.Join(prod, "make-widget", "checks.yaml"), sizeCheck)
	write(t, filepath.Join(prod, "checks", "object.yaml"), baseCheck)
	write(t, filepath.Join(prod, "make-widget", "fixtures", "widget.json"), `{"size": 1}`)
	good, bad := filepath.Join(dir, "good"), filepath.Join(dir, "bad")
	write(t, filepath.Join(good, "widget.json"), `{"size": 3}`)
	write(t, filepath.Join(bad, "widget.json"), `{"size": 4}`)
	p, err := Load(dir, "widgets")
	if err != nil {
		t.Fatal(err)
	}
	task, _ := p.Task("make-widget")
	if cs := task.Checks.Checks; len(cs) != 2 || cs[0].ID != "widget" || cs[1].ID != "size" {
		t.Fatalf("include not spliced in: %#v", cs)
	}
	if v, err := p.EvaluateDir(task, good, ""); err != nil || v.Outcome != "competent" {
		t.Fatalf("good: %#v %v", v, err)
	}
	if v, _ := p.EvaluateDir(task, bad, ""); v.Outcome != "wrong" || v.Message != "size is 4, not 3" {
		t.Fatalf("bad: %#v", v)
	}
}

func TestRejects(t *testing.T) {
	head := "# Product: X\n- **Format:** ttc-study/1\n## Docsets\n### Docset: d\n## Proctor\n```prompt\np\n```\n"
	for name, src := range map[string]string{
		"no format":                  "# Product: X\n## Docsets\n### Docset: d\n## Proctor\n```prompt\np\n```\n",
		"task at the wrong level":    head + "## Customer: C\n### Use case: U\n### Task: t\n",
		"task outside a use case":    head + "## Customer: C\n#### Task: t\n",
		"unknown field":              head + "## Customer: C\n### Use case: U\n- **Outcome:** o\n- **Priority:** high\n",
		"field after subheading":     head + "## Customer: C\n### Use case: U\n#### Notes\n- **Outcome:** o\n",
		"two task prompts":           head + "## Customer: C\n### Use case: U\n#### Task: t\n```prompt\na\n```\n```prompt\nb\n```\n",
		"prompt in a use case":       head + "## Customer: C\n### Use case: U\n```prompt\na\n```\n",
		"empty task proctor":         head + "## Customer: C\n### Use case: U\n#### Task: t\n##### Proctor\n",
		"two checks files":           head + "## Customer: C\n### Use case: U\n#### Task: t\n- **Checks:** `a.yaml`, `b.yaml`\n",
		"answer field (removed)":     head + "## Customer: C\n### Use case: U\n#### Task: t\n- **Answer:** `a.json`\n",
		"unclosed block":             head + "```prompt\nhi\n",
		"no docsets":                 "# Product: X\n- **Format:** ttc-study/1\n## Proctor\n```prompt\np\n```\n",
		"reserved title misplaced":   head + "## Customer: C\n### Proctor\n",
		"docset starting with a dot": strings.Replace(head, "Docset: d", "Docset: .d", 1),
		"docset with a slash":        strings.Replace(head, "Docset: d", "Docset: v1/2", 1),
	} {
		if _, err := parse(src); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestDocsetNamedForAVersion(t *testing.T) {
	src := "# Product: X\n- **Format:** ttc-study/1\n## Docsets\n### Docset: v0.2.0\n## Proctor\n```prompt\np\n```\n"
	p, err := parse(src)
	if err != nil || len(p.Docsets) != 1 || p.Docsets[0].Name != "v0.2.0" {
		t.Fatalf("%v %#v", err, p)
	}
}

func TestRejectsOutsideTaskDir(t *testing.T) {
	dir := t.TempDir()
	prod := filepath.Join(dir, "products", "widgets")
	write(t, filepath.Join(prod, "product.md"), strings.Replace(sample, "[checks](make-widget/checks.yaml)", "[checks](checks/object.yaml)", 1))
	write(t, filepath.Join(prod, "checks", "object.yaml"), baseCheck)
	write(t, filepath.Join(prod, "make-widget", "fixtures", "widget.json"), `{}`)
	if _, err := Load(dir, "widgets"); err == nil || !strings.Contains(err.Error(), "must be inside make-widget/") {
		t.Fatalf("want a task-directory error, got %v", err)
	}
}
