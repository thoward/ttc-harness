package study

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHumanSession(t *testing.T) {
	script := "\n\nwhat is span?\n" + strings.Repeat("again?\n", MaxHelpRounds) + "stuck\nno docs\n"
	var out bytes.Buffer
	h := &Human{In: strings.NewReader(script), Out: &out}
	dir := t.TempDir()
	r := &Result{}
	asked := 0
	_, err := h.session(context.Background(), r, dir, "instructions", func(q string) (string, error) {
		asked++
		return "answer to " + q, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "stuck.txt"))
	if string(b) != "no docs\n" || r.ILF != MaxHelpRounds+1 || asked != MaxHelpRounds || len(r.QA) != MaxHelpRounds+1 ||
		r.QA[0].Answer != "answer to what is span?" || r.QA[MaxHelpRounds].Note == "" || r.FinalParticipantMessage != "no docs" {
		t.Fatalf("stuck=%q ILF=%d asked=%d QA=%+v", b, r.ILF, asked, r.QA)
	}

	// A person proctoring answers at the same terminal, ending with a line holding a period.
	h = &Human{In: strings.NewReader("It's under\ngeometry.\n.\n")}
	h.Out = &out
	if a, err := h.expert(context.Background(), "where?"); err != nil || a != "It's under\ngeometry." {
		t.Fatalf("%q %v", a, err)
	}

	// Input that ends early is an error, not a finished run.
	h = &Human{In: strings.NewReader("\nwhat?\n"), Out: &out}
	if _, err := h.session(context.Background(), &Result{}, dir, "", func(string) (string, error) { return "", nil }); err != errInputEnded {
		t.Fatalf("got %v", err)
	}
}

func TestParticipantPrompt(t *testing.T) {
	if participantPrompt("claude-cli", false) != ParticipantPrompt {
		t.Fatal("the CLI's prompt changed")
	}
	api := participantPrompt("anthropic", false)
	if !strings.Contains(api, "read_file, search_files and list_files, to explore") || !strings.Contains(api, "and write_file, to save") {
		t.Fatalf("tool names not replaced:\n%s", api)
	}
}

func TestNamedBatch(t *testing.T) {
	root := t.TempDir()
	m := &Manifest{BatchID: "pilot", Product: "p", Tasks: []string{"a"}, ParticipantModel: "human"}
	dir, err := StartBatch(root, m)
	if err != nil || filepath.Base(dir) != "pilot" {
		t.Fatal(err, dir)
	}
	m.Finish(dir, 1, 0)
	m2 := &Manifest{BatchID: "pilot", Product: "p", Tasks: []string{"b"}, ParticipantModel: "human"}
	if _, err := StartBatch(root, m2); err != nil {
		t.Fatal(err)
	}
	m2.Finish(dir, 1, 1)
	if m2.Runs != 2 || m2.Errored != 1 || strings.Join(m2.Tasks, ",") != "a,b" || m2.Mixed {
		t.Fatalf("%+v", m2)
	}
	if _, err := StartBatch(root, &Manifest{BatchID: "pilot", Product: "other"}); err == nil {
		t.Error("another product's batch was added to")
	}
	if _, err := StartBatch(root, &Manifest{BatchID: "../x", Product: "p"}); err == nil {
		t.Error("a batch name with a slash was accepted")
	}
}

func TestNoProctorPrompts(t *testing.T) {
	for _, p := range []string{participantPrompt("claude-cli", true), participantPrompt("anthropic", true), humanPrompt(true)} {
		if strings.Contains(p, "expert") || strings.Contains(p, "question.txt") || !strings.Contains(p, "stuck") {
			t.Errorf("no-proctor prompt still offers help, or lost stuck:\n%s", p)
		}
	}
	if humanPrompt(false) != HumanPrompt {
		t.Error("the human prompt changed")
	}
}

func TestProctorMessage(t *testing.T) {
	first := proctorMessage(nil, "how do I resize?")
	if !strings.Contains(first, "their own copy of the documentation") || !strings.Contains(first, "<question>\nhow do I resize?\n</question>") || strings.Contains(first, "asked you before") {
		t.Fatalf("first:\n%s", first)
	}
	later := proctorMessage([]QA{{Question: "q1", Answer: "use --size"}}, "it says no such flag")
	for _, want := range []string{"asked you before", "<question n=\"1\">\nq1\n</question>", "<your-answer n=\"1\">\nuse --size\n</your-answer>", "Their new question:\n\n<question>\nit says no such flag\n</question>"} {
		if !strings.Contains(later, want) {
			t.Fatalf("missing %q in:\n%s", want, later)
		}
	}
}
