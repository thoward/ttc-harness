package study

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Manifest describes one `ttc run`: a batch. Its results go in their own directory,
// <results>/<batch-id>/, next to batch.json, so reruns don't mix with earlier results.
type Manifest struct {
	BatchID          string   `json:"batch_id"`
	TTCVersion       string   `json:"ttc_version"`
	Product          string   `json:"product"`
	Tasks            []string `json:"tasks"`
	Docsets          []string `json:"docsets"`
	Reps             int      `json:"reps"`
	Parallel         int      `json:"parallel"`
	ParticipantModel string   `json:"participant_model"`
	ProctorModel     string   `json:"proctor_model"`
	StartedAt        string   `json:"started_at"`
	FinishedAt       string   `json:"finished_at,omitempty"`
	Runs             int      `json:"runs"`
	Errored          int      `json:"errored"`
	// Mixed is set when runs were added to the batch with other models or another ttc version
	// than it started with: each result records its own.
	Mixed bool `json:"mixed,omitempty"`

	priorRuns, priorErrored int
}

// StartBatch creates the batch's directory under root and writes batch.json, returning the
// directory. A batch is named for the time it starts, unless m.BatchID names it; a named batch
// that exists already is added to, so runs made one at a time (people, say) can share one.
func StartBatch(root string, m *Manifest) (string, error) {
	now := time.Now().UTC()
	m.StartedAt = now.Format(time.RFC3339)
	if m.BatchID != "" {
		if !batchName.MatchString(m.BatchID) {
			return "", fmt.Errorf("batch name %q: use letters, digits, '.', '_' and '-'", m.BatchID)
		}
		dir := filepath.Join(root, m.BatchID)
		if b, err := os.ReadFile(filepath.Join(dir, "batch.json")); err == nil {
			var old Manifest
			if err := json.Unmarshal(b, &old); err != nil {
				return "", fmt.Errorf("%s: %w", dir, err)
			}
			if old.Product != m.Product {
				return "", fmt.Errorf("batch %s is of %s, not %s", m.BatchID, old.Product, m.Product)
			}
			m.StartedAt = old.StartedAt
			m.Tasks, m.Docsets = union(old.Tasks, m.Tasks), union(old.Docsets, m.Docsets)
			m.priorRuns, m.priorErrored = old.Runs, old.Errored
			if old.ParticipantModel != m.ParticipantModel || old.ProctorModel != m.ProctorModel || old.TTCVersion != m.TTCVersion {
				m.Mixed = true
			}
		} else if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		return dir, m.write(dir)
	}
	base := now.Format("20060102T150405Z")
	m.BatchID = base
	for n := 2; ; n++ {
		dir := filepath.Join(root, m.BatchID)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return "", err
			}
			return dir, m.write(dir)
		}
		m.BatchID = fmt.Sprintf("%s-%d", base, n)
	}
}

var batchName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func union(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Finish records how the batch ended.
func (m *Manifest) Finish(dir string, runs, errored int) error {
	m.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	m.Runs, m.Errored = m.priorRuns+runs, m.priorErrored+errored
	return m.write(dir)
}

func (m *Manifest) write(dir string) error {
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(filepath.Join(dir, "batch.json"), append(b, '\n'), 0o644)
}
