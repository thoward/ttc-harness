package study

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadResults reads every result file under dir, including in batch subdirectories. A result
// written before batches existed takes its batch from its directory's name.
func LoadResults(dir string) ([]Result, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".json") && d.Name() != "batch.json" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []Result
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var r Result
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if r.RunID == "" || r.Outcome == "" {
			return nil, fmt.Errorf("%s: not a result from this version of ttc", path)
		}
		if r.BatchID == "" {
			r.BatchID = filepath.Base(filepath.Dir(path))
		}
		if r.Participant == "" {
			r.Participant = "agent"
		}
		out = append(out, r)
	}
	return out, nil
}

const header = "| %s | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) | Steps (mean) | Tokens (k, mean) | Docs read (k chars, mean) |\n" +
	"|---|---:|---:|---:|---:|---:|---:|---:|---:|\n"

func row(w io.Writer, label string, runs []Result) {
	var comp, wrong, none, ilf, tok, steps, docs int
	var secs float64
	for _, r := range runs {
		switch r.Outcome {
		case "competent":
			comp++
		case "wrong":
			wrong++
		default:
			none++
		}
		ilf += r.ILF
		secs += r.TTCSeconds
		tok += r.Effort.Tokens
		steps += r.Effort.Steps
		docs += r.Effort.DocsCharsRead
	}
	n := float64(len(runs))
	effort := fmt.Sprintf("%.1f | %.0f | %.1f", float64(steps)/n, float64(tok)/n/1000, float64(docs)/n/1000)
	if runs[0].Participant == "human" { // rows don't mix people and agents; a person's effort isn't observed
		effort = "– | – | –"
	}
	fmt.Fprintf(w, "| %s | %d/%d | %d | %d | %d | %.0f | %s |\n", label, comp, len(runs), wrong, none, ilf, secs/n, effort)
}

// Summarize prints Markdown tables: one row per task and docset, then per role (task roles come
// from product.md, e.g. "new feature" and "control"), and optionally every run of one task.
func Summarize(w io.Writer, results []Result, runsOf string) {
	type key struct{ a, b string }
	cells := map[key][]Result{}
	roles := map[key][]Result{}
	batches, kinds := map[string]bool{}, map[string]bool{}
	for _, r := range results {
		batches[r.BatchID] = true
		kinds[r.Participant] = true
	}
	// Results from more than one batch are kept apart, so two batches can be compared, and so are
	// people's and agents'.
	byBatch, byKind := len(batches) > 1, len(kinds) > 1
	label := ""
	if byBatch {
		label += "Batch / "
	}
	if byKind {
		label += "Participant / "
	}
	prefix := func(r Result) string {
		p := ""
		if byBatch {
			p += r.BatchID + " / "
		}
		if byKind {
			p += r.Participant + " / "
		}
		return p
	}
	for _, r := range results {
		cells[key{prefix(r) + r.Task, r.Docset}] = append(cells[key{prefix(r) + r.Task, r.Docset}], r)
		roles[key{prefix(r) + r.Role, r.Docset}] = append(roles[key{prefix(r) + r.Role, r.Docset}], r)
	}
	sorted := func(m map[key][]Result) []key {
		var ks []key
		for k := range m {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return ks[i].a+"\x00"+ks[i].b < ks[j].a+"\x00"+ks[j].b })
		return ks
	}

	if label == "" {
		fmt.Fprintf(w, header, "Task / docset")
	} else {
		fmt.Fprintf(w, header, label+"task / docset")
	}
	for _, k := range sorted(cells) {
		row(w, k.a+" / "+k.b, cells[k])
	}
	hasRoles := false
	for k := range roles {
		hasRoles = hasRoles || !strings.HasSuffix(k.a, " / ") && k.a != ""
	}
	if hasRoles { // the per-role table only adds something when the study gives tasks roles
		if label == "" {
			fmt.Fprintf(w, "\n"+header, "Role / docset")
		} else {
			fmt.Fprintf(w, "\n"+header, label+"role / docset")
		}
		for _, k := range sorted(roles) {
			label := k.a
			if label == "" || strings.HasSuffix(label, " / ") {
				label += "(no role)"
			}
			row(w, label+" / "+k.b, roles[k])
		}
	}

	if runsOf != "" {
		fmt.Fprint(w, "\n| Docset | Outcome | ILF | TTC (s) | Steps | Tokens (k) | Docs read (chars) | Run |\n|---|---|---:|---:|---:|---:|---:|---|\n")
		var runs []Result
		for _, r := range results {
			if r.Task == runsOf {
				runs = append(runs, r)
			}
		}
		sort.Slice(runs, func(i, j int) bool { return runs[i].Docset+runs[i].RunID < runs[j].Docset+runs[j].RunID })
		for _, r := range runs {
			fmt.Fprintf(w, "| %s | %s | %d | %.0f | %d | %.0f | %s | %s |\n", r.Docset, r.Outcome, r.ILF,
				r.TTCSeconds, r.Effort.Steps, float64(r.Effort.Tokens)/1000, commas(r.Effort.DocsCharsRead), r.RunID)
		}
	}
}

func commas(n int) string {
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
