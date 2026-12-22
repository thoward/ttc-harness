package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func suite(t *testing.T, root, body string) *Suite {
	t.Helper()
	path := filepath.Join(root, "task", "checks.yaml")
	write(t, path, "format: ttc-study/1\nchecks:\n"+body)
	s, err := Load(path, root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEvaluate(t *testing.T) {
	root := t.TempDir()
	start := filepath.Join(root, "start")
	write(t, filepath.Join(start, "notes.txt"), "old")
	write(t, filepath.Join(start, "gone.txt"), "x")
	end := filepath.Join(root, "end")
	write(t, filepath.Join(end, "notes.txt"), "new")
	write(t, filepath.Join(end, "added.yaml"), "port: 8080\n")
	write(t, filepath.Join(end, "task.md"), "ignored: the runner's file")
	write(t, filepath.Join(root, "task", "echo.sh"), "#!/bin/sh\ncat\n")
	write(t, filepath.Join(root, "plugins", "upper", "plugin.yaml"),
		"format: ttc-plugin/1\nname: upper\nhooks: [check]\ncommand: [./run.sh]\noptions: [word]\n")
	write(t, filepath.Join(root, "plugins", "upper", "run.sh"),
		"#!/bin/sh\ncat >/dev/null\necho '{\"value\": \"LOUD\"}'\n")

	s := suite(t, root, `
  - id: changes
    diff: start
    required: true
    expect:
      - that: 'map(changes, #.path + " " + #.change) == ["added.yaml added", "gone.txt deleted", "notes.txt modified"]'
        else: 'changes are {{ changes }}'
  - id: config
    read: added.yaml
    parse: yaml
  - id: reply
    message: final
    parse: json
  - id: limits
    value: {max: 9000}
  - id: echoed
    exec: [./echo.sh]
    stdin: config
    parse: json
  - id: shout
    uses: upper
    with: {word: hi}
  - id: all_together
    expect:
      - that: config.port == 8080 && config.port < limits.max
        else: bad port
      - that: reply.answer == 42
        else: bad reply
      - that: echoed.exit == 0 && echoed.stdout.port == 8080
        else: 'exec gave {{ echoed }}'
      - that: 'missing == nil || missing <= 10'
        else: nil should short-circuit
      - that: shout == "LOUD"
        else: 'plugin gave {{ shout }}'
      - that: 'reply == {answer: 42} && config == {port: 8080} && echoed.stdout == config && limits == {max: 9000} && reply.answer / 4 == 10.5'
        else: 'data from JSON and YAML should compare equal: {{ reply }} {{ config }} {{ echoed.stdout }} {{ limits }}'
`)
	v, err := s.Evaluate(Context{Dir: end, Start: start, Message: `{"answer": 42}`})
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != Competent {
		t.Fatalf("%#v", v)
	}

	// An unchanged workspace is no attempt; a missing file is wrong; stuck.txt is giving up.
	if v, _ := s.Evaluate(Context{Dir: start, Start: start}); v.Outcome != NoAnswer {
		t.Fatalf("unchanged: %#v", v)
	}
	// Without required, no changes is an empty list, not a failure.
	untouched := suite(t, root, "  - id: changes\n    diff: start\n    expect:\n      - that: 'len(changes) == 0'\n        else: changed\n")
	if v, _ := untouched.Evaluate(Context{Dir: start, Start: start}); v.Outcome != Competent {
		t.Fatalf("unchanged, not required: %#v", v)
	}
	// A check with no `with` sends the plugin an empty mapping of options, not null.
	write(t, filepath.Join(root, "plugins", "opts", "plugin.yaml"),
		"format: ttc-plugin/1\nname: opts\nhooks: [check]\ncommand: [./run.sh]\n")
	write(t, filepath.Join(root, "plugins", "opts", "run.sh"),
		"#!/bin/sh\nif grep -q '\"options\":{}'; then echo '{\"value\": \"empty\"}'; else echo '{\"value\": \"other\"}'; fi\n")
	opts := suite(t, root, "  - id: o\n    uses: opts\n    expect:\n      - that: 'o == \"empty\"'\n        else: 'options were {{ o }}'\n")
	if v, _ := opts.Evaluate(Context{Dir: end, Start: start}); v.Outcome != Competent {
		t.Fatalf("no options: %#v", v)
	}
	os.Remove(filepath.Join(end, "added.yaml"))
	write(t, filepath.Join(end, "other.txt"), "x")
	reads := suite(t, root, "  - {id: config, read: added.yaml}\n")
	if v, _ := reads.Evaluate(Context{Dir: end, Start: start}); v.Outcome != Wrong || v.Message != "added.yaml doesn't exist" {
		t.Fatalf("missing file: %#v", v)
	}
	write(t, filepath.Join(end, "stuck.txt"), "the docs don't cover ports")
	if v, _ := s.Evaluate(Context{Dir: end, Start: start}); v.Outcome != NoAnswer || !strings.Contains(v.Message, "don't cover ports") {
		t.Fatalf("stuck: %#v", v)
	}
}

func TestRejects(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "plugins", "p", "plugin.yaml"),
		"format: ttc-plugin/1\nname: p\nhooks: [check]\ncommand: [x]\noptions: [a]\n")
	for name, body := range map[string]string{
		"two actions":       "  - {id: x, read: a, let: '1'}\n",
		"action without id": "  - {read: a}\n",
		"does nothing":      "  - {id: x}\n",
		"duplicate id":      "  - {id: x, let: '1'}\n  - {id: x, let: '2'}\n",
		"bad expression":    "  - {id: x, let: '1 +'}\n",
		"no else":           "  - expect: [{that: 'true'}]\n",
		"unknown key":       "  - {id: x, let: '1', when: always}\n",
		"parse on let":      "  - {id: x, let: '1', parse: json}\n",
		"required on let":   "  - {id: x, let: '1', required: true}\n",
		"read escapes":      "  - {id: x, read: ../secret}\n",
		"unknown plugin":    "  - {id: x, uses: nope}\n",
		"unknown option":    "  - {id: x, uses: p, with: {b: 1}}\n",
		"include outside":   "  - include: ../../elsewhere.yaml\n",
	} {
		path := filepath.Join(root, "task", "checks.yaml")
		write(t, path, "format: ttc-study/1\nchecks:\n"+body)
		if _, err := Load(path, root); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
