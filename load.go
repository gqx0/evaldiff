package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Case is a single evaluation example inside a run file.
type Case struct {
	ID     string   `json:"id"`
	Passed bool     `json:"passed"`
	Score  float64  `json:"score"`
	Tags   []string `json:"tags,omitempty"`
}

// Run is the top-level document produced by an eval harness.
type Run struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at,omitempty"`
	Cases     []Case `json:"cases"`
}

// LoadRun reads and validates a run file from disk.
func LoadRun(path string) (*Run, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var run Run
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(run.Cases) == 0 {
		return nil, fmt.Errorf("%s has no cases", path)
	}
	seen := make(map[string]struct{}, len(run.Cases))
	for i := range run.Cases {
		id := strings.TrimSpace(run.Cases[i].ID)
		if id == "" {
			return nil, fmt.Errorf("%s: case %d has an empty id", path, i)
		}
		if _, dup := seen[id]; dup {
			return nil, fmt.Errorf("%s: duplicate case id %q", path, id)
		}
		seen[id] = struct{}{}
		run.Cases[i].ID = id
	}
	return &run, nil
}

func (r *Run) index() map[string]Case {
	idx := make(map[string]Case, len(r.Cases))
	for _, c := range r.Cases {
		idx[c.ID] = c
	}
	return idx
}
