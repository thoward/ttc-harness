package product

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "# Product: Widgets\n\nProse is ignored.\n\n" +
	"## Docsets\n\n- **full**: everything\n- **none**: nothing at all,\n  wrapped onto a second line\n\n" +
	"## Proctor\n\n```prompt\nBe an expert.\n```\n\n" +
	"## Check base: json-object\n\n- **Parse:** json\n\n```rule fail=\"not an object\"\ntype(answer) == \"map\"\n```\n\n" +
	"## Customer: A builder {#builder}\n\n### Use case: Build a widget {#build}\n\n" +
	"- **Outcome:** A widget exists,\n  and it works.\n\n" +
	"#### Task: make-widget\n\n- **Role:** control\n- **Answer:** `answer.json`\n\nNotes for people.\n\n" +
	"````prompt\nMake a widget. Example:\n```json\n{\"size\": 3}\n```\n````\n\n" +
	"```json\n{\"this\": \"is prose, not a check\"}\n```\n\n" +
	"##### Check\n\n- **Extends:** json-object\n\n```let size\nanswer.size ?? 0\n```\n\n" +
	"```rule fail=\"size is {{ size }}, not 3\"\nsize == 3\n```\n\n" +
	"```append tests\n[{\"x\": 1}]\n```\n\n" +
	"##### Fixtures\n\n- pass `good.json`: right size\n- fail `bad.json`: wrong size\n"

func TestParse(t *testing.T) {
	p, err := parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Widgets" || strings.TrimSpace(p.Proctor) != "Be an expert." {
		t.Fatalf("product: %q %q", p.Name, p.Proctor)
	}
	if len(p.Docsets) != 2 || p.Docsets[1].Description != "nothing at all, wrapped onto a second line" {
		t.Fatalf("docsets: %#v", p.Docsets)
	}
	u := p.Customers[0].UseCases[0]
	if p.Customers[0].ID != "builder" || u.ID != "build" || u.Outcome != "A widget exists, and it works." {
		t.Fatalf("customer/use case: %#v", p.Customers[0])
	}
	task := u.Tasks[0]
	if task.ID != "make-widget" || task.Role != "control" || task.Answer != "answer.json" {
		t.Fatalf("task: %#v", task)
	}
	if !strings.Contains(task.Prompt, "```json") {
		t.Fatalf("a longer fence should keep the inner one: %q", task.Prompt)
	}
	if task.Check.Extends != "json-object" || len(task.Check.Let) != 1 || len(task.Check.Rules) != 1 || len(task.Check.Append["tests"]) != 1 {
		t.Fatalf("check: %#v", task.Check)
	}
	if len(task.Fixtures) != 2 || task.Fixtures[1].Expect != "fail" || task.Fixtures[1].Why != "wrong size" {
		t.Fatalf("fixtures: %#v", task.Fixtures)
	}
	if base := p.CheckBases["json-object"]; base.Parse != "json" || len(base.Rules) != 1 {
		t.Fatalf("check base: %#v", base)
	}
}

func TestLoadMergesAndGrades(t *testing.T) {
	dir := t.TempDir()
	prod := filepath.Join(dir, "products", "widgets")
	os.MkdirAll(prod, 0o755)
	os.WriteFile(filepath.Join(prod, "product.md"), []byte(sample), 0o644)
	os.WriteFile(filepath.Join(prod, "good.json"), []byte(`{"size": 3}`), 0o644)
	os.WriteFile(filepath.Join(prod, "bad.json"), []byte(`{"size": 4}`), 0o644)
	p, err := Load(dir, "widgets")
	if err != nil {
		t.Fatal(err)
	}
	task, _ := p.Task("make-widget")
	if len(task.Check.Rules) != 2 || task.Check.Parse != "json" {
		t.Fatalf("base not merged: %#v", task.Check)
	}
	for _, f := range task.Fixtures {
		res, err := task.Check.Grade(p.Path(f.File))
		if err != nil {
			t.Fatal(err)
		}
		if res.Passed != (f.Expect == "pass") {
			t.Fatalf("%s: %#v", f.File, res)
		}
		if f.Expect == "fail" && res.Message != "size is 4, not 3" {
			t.Fatalf("message: %q", res.Message)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for name, src := range map[string]string{
		"task outside a use case": "# Product: X\n## Customer: C\n#### Task: t\n",
		"rule without a message":  "# Product: X\n## Check base: b\n```rule\ntrue\n```\n",
		"unclosed block":          "# Product: X\n```prompt\nhi\n",
		"bad fixture bullet":      "# Product: X\n## Customer: C\n### Use case: U\n#### Task: t\n##### Fixtures\n- maybe `x`\n",
	} {
		if _, err := parse(src); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
