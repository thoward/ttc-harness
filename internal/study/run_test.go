package study

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/thoward/ttc-harness/internal/check"
)

// A task's fixtures are copied whole, so an untouched working directory has no changes; a docset's
// dotfiles (its provenance notes) aren't part of it.
func TestCopyTree(t *testing.T) {
	src := t.TempDir()
	for _, f := range []string{"a.json", "sub/.gitkeep", "sub/.notes/x.md"} {
		p := filepath.Join(src, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(f), 0o644)
	}
	work := t.TempDir()
	if err := copyTree(src, work, true); err != nil {
		t.Fatal(err)
	}
	if changes, err := check.Diff(src, work); err != nil || len(changes) != 0 {
		t.Fatalf("fixtures: %v %v", changes, err)
	}
	docs := t.TempDir()
	if err := copyTree(src, docs, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(docs, "sub", ".gitkeep")); !os.IsNotExist(err) {
		t.Fatal("a docset's dotfiles were copied")
	}
	if treeHash(src, true) == treeHash(src, false) {
		t.Fatal("the fixtures' fingerprint should cover their dotfiles")
	}
}
