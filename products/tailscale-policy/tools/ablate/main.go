// Command ablate makes an ablated docset: a copy of docsets/<docset> with the edits in ablation.json
// applied, written to docsets/<docset>-ablated. It only removes text, never writes any, and it fails loudly if a declared
// edit doesn't match the docs exactly, so it can't drift silently when Tailscale's docs change.
//
// This is part of the Tailscale example, not of ttc: ttc only sees docsets, not how they were made.
//
//	go run ./products/tailscale-policy/tools/ablate --docset 2026-12-16
//
// ablation.json:
//
//	{
//	  "description": "what this docset simulates",
//	  "edits": [{
//	    "source": "path/within/full.md",
//	    "remove_sections": ["Heading"],            // a whole "## Heading" up to the next "## "
//	    "strip_substrings": ["exact text"],        // must appear exactly once
//	    "remove_spans": [{"from": "start", "to": "end"}]  // from start up to (not including) end
//	  }],
//	  "must_not_contain": ["text"]                 // fails if any survives anywhere in the copy
//	}
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type span struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type edit struct {
	Source          string   `json:"source"`
	RemoveSections  []string `json:"remove_sections"`
	StripSubstrings []string `json:"strip_substrings"`
	RemoveSpans     []span   `json:"remove_spans"`
}

type spec struct {
	Description    string   `json:"description"`
	Edits          []edit   `json:"edits"`
	MustNotContain []string `json:"must_not_contain"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ablate:", err)
		os.Exit(1)
	}
}

func run() error {
	docset := flag.String("docset", "", "the docset to ablate, e.g. 2026-12-16; writes <docset>-ablated")
	flag.Parse()
	if *docset == "" {
		return fmt.Errorf("--docset is required")
	}
	product := "products/tailscale-policy"
	raw, err := os.ReadFile(filepath.Join(product, "tools/ablate/ablation.json"))
	if err != nil {
		return fmt.Errorf("%w (run this from the repository root)", err)
	}
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	full := filepath.Join(product, "docsets", *docset)
	out := full + "-ablated"
	if _, err := os.Stat(full); err != nil {
		return fmt.Errorf("no docset at %s: run `ttc mirror --product tailscale-policy https://tailscale.com/docs/` first", full)
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := copyTree(full, out); err != nil {
		return err
	}
	for _, e := range s.Edits {
		path := filepath.Join(out, e.Source)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		before := string(b)
		after, err := apply(before, e)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Source, err)
		}
		if after == before {
			return fmt.Errorf("%s: the declared edits changed nothing", e.Source)
		}
		if err := os.WriteFile(path, []byte(after), 0o644); err != nil {
			return err
		}
		fmt.Println("ablated", e.Source)
	}
	var survivors []string
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, needle := range s.MustNotContain {
			if strings.Contains(string(b), needle) {
				rel, _ := filepath.Rel(out, path)
				survivors = append(survivors, fmt.Sprintf("%s: %q", rel, needle))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(survivors) > 0 {
		return fmt.Errorf("still documented after ablation:\n  %s", strings.Join(survivors, "\n  "))
	}
	fmt.Printf("%d pages edited -> %s\n", len(s.Edits), out)
	return nil
}

func apply(text string, e edit) (string, error) {
	for _, h := range e.RemoveSections {
		re := regexp.MustCompile(`(?s)\n##\s+` + regexp.QuoteMeta(h) + `\s*\n.*?(\n##\s|\z)`)
		locs := re.FindAllStringSubmatchIndex(text, -1)
		if len(locs) != 1 {
			return "", fmt.Errorf("expected exactly one '## %s' section, found %d", h, len(locs))
		}
		l := locs[0]
		text = text[:l[0]] + "\n" + text[l[2]:]
	}
	for _, sub := range e.StripSubstrings {
		if n := strings.Count(text, sub); n != 1 {
			return "", fmt.Errorf("expected this text exactly once, found %d: %.80q", n, sub)
		}
		text = strings.Replace(text, sub, "", 1)
	}
	for _, sp := range e.RemoveSpans {
		if n := strings.Count(text, sp.From); n != 1 {
			return "", fmt.Errorf("expected span start exactly once, found %d: %.80q", n, sp.From)
		}
		i := strings.Index(text, sp.From)
		j := strings.Index(text[i+len(sp.From):], sp.To)
		if j < 0 {
			return "", fmt.Errorf("span end not found after %.60q: %.80q", sp.From, sp.To)
		}
		text = text[:i] + text[i+len(sp.From)+j:]
	}
	return regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n"), nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if d.Name() == ".mirrored" { // provenance of the source, not of this docset
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}
