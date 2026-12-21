package study

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBatches(t *testing.T) {
	root := t.TempDir()
	m := &Manifest{Product: "p"}
	dirA, err := StartBatch(root, m)
	if err != nil {
		t.Fatal(err)
	}
	dirB, err := StartBatch(root, &Manifest{Product: "p"}) // same second: gets a suffix
	if err != nil || dirA == dirB {
		t.Fatalf("second batch: %v %s", err, dirB)
	}
	for i, dir := range []string{dirA, dirB} {
		r := Result{RunID: "r" + string(rune('a'+i)), Task: "t", Docset: "d", Outcome: "competent", ILF: i}
		b, _ := json.Marshal(r) // no batch_id: taken from the directory
		os.WriteFile(filepath.Join(dir, r.RunID+".json"), b, 0o644)
	}
	results, err := LoadResults(root)
	if err != nil || len(results) != 2 {
		t.Fatalf("%v %d", err, len(results))
	}
	var out bytes.Buffer
	Summarize(&out, results, "")
	if !strings.Contains(out.String(), "| Batch / task / docset |") || !strings.Contains(out.String(), filepath.Base(dirB)+" / t / d") {
		t.Fatalf("batches not kept apart:\n%s", out.String())
	}
	one, _ := LoadResults(dirA)
	out.Reset()
	Summarize(&out, one, "")
	if !strings.HasPrefix(out.String(), "| Task / docset |") {
		t.Fatalf("one batch:\n%s", out.String())
	}
}
