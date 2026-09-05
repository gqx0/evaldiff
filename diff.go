package main

import "sort"

// Change kinds reported by Compare.
const (
	KindRegressed = "regressed"
	KindDropped   = "dropped"
	KindFixed     = "fixed"
	KindImproved  = "improved"
	KindAdded     = "added"
	KindRemoved   = "removed"
)

// Change describes one case whose outcome moved between runs.
type Change struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"`
	BasePassed bool    `json:"base_passed"`
	NewPassed  bool    `json:"new_passed"`
	BaseScore  float64 `json:"base_score"`
	NewScore   float64 `json:"new_score"`
	Delta      float64 `json:"delta"`
}

// Report is the machine-readable result of comparing two runs.
type Report struct {
	Threshold float64        `json:"threshold"`
	BaseModel string         `json:"base_model"`
	NewModel  string         `json:"new_model"`
	BaseCases int            `json:"base_cases"`
	NewCases  int            `json:"new_cases"`
	Counts    map[string]int `json:"counts"`
	Changes   []Change       `json:"changes"`
}

// Compare walks both runs and classifies every meaningful movement.
func Compare(base, next *Run, threshold float64) Report {
	report := Report{
		Threshold: threshold,
		BaseModel: base.Model,
		NewModel:  next.Model,
		BaseCases: len(base.Cases),
		NewCases:  len(next.Cases),
		Counts:    make(map[string]int),
		Changes:   make([]Change, 0, 8),
	}
	baseIdx := base.index()
	seen := make(map[string]bool, len(next.Cases))
	for _, current := range next.Cases {
		seen[current.ID] = true
		previous, ok := baseIdx[current.ID]
		if !ok {
			report.Changes = append(report.Changes, Change{
				ID:        current.ID,
				Kind:      KindAdded,
				NewPassed: current.Passed,
				NewScore:  current.Score,
			})
			continue
		}
		delta := current.Score - previous.Score
		change := Change{
			ID:         current.ID,
			BasePassed: previous.Passed,
			NewPassed:  current.Passed,
			BaseScore:  previous.Score,
			NewScore:   current.Score,
			Delta:      delta,
		}
		switch {
		case previous.Passed && !current.Passed:
			change.Kind = KindRegressed
		case !previous.Passed && current.Passed:
			change.Kind = KindFixed
		case threshold > 0 && delta <= -threshold:
			change.Kind = KindDropped
		case threshold > 0 && delta >= threshold:
			change.Kind = KindImproved
		default:
			continue
		}
		report.Changes = append(report.Changes, change)
	}
	missing := make([]string, 0, 4)
	for _, previous := range base.Cases {
		if !seen[previous.ID] {
			missing = append(missing, previous.ID)
		}
	}
	sort.Strings(missing)
	for _, id := range missing {
		previous := baseIdx[id]
		report.Changes = append(report.Changes, Change{
			ID:         id,
			Kind:       KindRemoved,
			BasePassed: previous.Passed,
			BaseScore:  previous.Score,
		})
	}
	for _, change := range report.Changes {
		report.Counts[change.Kind]++
	}
	return report
}

// HasRegressions reports whether the run lost passing cases or score.
func (r Report) HasRegressions() bool {
	return r.Counts[KindRegressed] > 0 || r.Counts[KindDropped] > 0
}
