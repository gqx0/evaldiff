package main

import (
	"fmt"
	"io"
)

// RenderText writes a human-readable diff summary.
func RenderText(w io.Writer, r Report) {
	fmt.Fprintf(w, "evaldiff threshold=%.4f\n", r.Threshold)
	fmt.Fprintf(w, "base %s (%d cases) -> new %s (%d cases)\n",
		modelLabel(r.BaseModel), r.BaseCases, modelLabel(r.NewModel), r.NewCases)
	fmt.Fprintf(w, "regressed=%d dropped=%d fixed=%d improved=%d added=%d removed=%d\n",
		r.Counts[KindRegressed], r.Counts[KindDropped], r.Counts[KindFixed],
		r.Counts[KindImproved], r.Counts[KindAdded], r.Counts[KindRemoved])
	if len(r.Changes) == 0 {
		fmt.Fprintln(w, "no changes above threshold")
		return
	}
	for _, change := range r.Changes {
		fmt.Fprintf(w, "%-10s %-28s %s\n", change.Kind, change.ID, describeChange(change))
	}
}

func describeChange(c Change) string {
	switch c.Kind {
	case KindAdded:
		return fmt.Sprintf("score=%.4f passed=%t", c.NewScore, c.NewPassed)
	case KindRemoved:
		return fmt.Sprintf("score=%.4f passed=%t", c.BaseScore, c.BasePassed)
	default:
		return fmt.Sprintf("%.4f -> %.4f (%+.4f) passed=%t->%t",
			c.BaseScore, c.NewScore, c.Delta, c.BasePassed, c.NewPassed)
	}
}

func modelLabel(name string) string {
	if name == "" {
		return "(unnamed)"
	}
	return name
}
