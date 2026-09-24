package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeRun(t *testing.T, dir, name string, run Run) string {
	t.Helper()
	raw, err := json.Marshal(run)
	if err != nil {
		t.Fatalf("marshal %s: %v", name, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestCompareClassifiesEveryKind(t *testing.T) {
	base := &Run{Model: "v1", Cases: []Case{
		{ID: "a", Passed: true, Score: 0.9},
		{ID: "b", Passed: true, Score: 0.8},
		{ID: "c", Passed: false, Score: 0.4},
		{ID: "d", Passed: true, Score: 0.7},
		{ID: "f", Passed: true, Score: 0.5},
	}}
	next := &Run{Model: "v2", Cases: []Case{
		{ID: "a", Passed: true, Score: 0.9},
		{ID: "b", Passed: false, Score: 0.7},
		{ID: "c", Passed: true, Score: 0.5},
		{ID: "d", Passed: true, Score: 0.6},
		{ID: "e", Passed: true, Score: 0.6},
	}}
	report := Compare(base, next, 0.05)
	want := map[string]int{
		KindRegressed: 1,
		KindFixed:     1,
		KindDropped:   1,
		KindAdded:     1,
		KindRemoved:   1,
	}
	for kind, count := range want {
		if report.Counts[kind] != count {
			t.Fatalf("count %s = %d, want %d", kind, report.Counts[kind], count)
		}
	}
	if !report.HasRegressions() {
		t.Fatal("expected regressions to be reported")
	}
}

func TestCompareStableRuns(t *testing.T) {
	run := &Run{Model: "v1", Cases: []Case{{ID: "a", Passed: true, Score: 0.9}}}
	report := Compare(run, run, 0.02)
	if len(report.Changes) != 0 {
		t.Fatalf("expected no changes, got %d", len(report.Changes))
	}
	if report.HasRegressions() {
		t.Fatal("stable run must not report regressions")
	}
}

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"base.json", "new.json", "--threshold", "0.1", "--json"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if opts.basePath != "base.json" || opts.newPath != "new.json" {
		t.Fatalf("unexpected paths: %+v", opts)
	}
	if opts.threshold != 0.1 || !opts.jsonOut {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if _, err := parseArgs([]string{"only.json"}); err == nil {
		t.Fatal("expected error for missing run file")
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	basePath := writeRun(t, dir, "base.json", Run{Model: "v1", Cases: []Case{{ID: "a", Passed: true, Score: 0.9}}})
	nextPath := writeRun(t, dir, "next.json", Run{Model: "v2", Cases: []Case{{ID: "a", Passed: false, Score: 0.3}}})
	var out, errOut bytes.Buffer
	if code := run([]string{basePath, nextPath}, &out, &errOut); code != 1 {
		t.Fatalf("exit code = %d, want 1 (stderr: %s)", code, errOut.String())
	}
	if code := run([]string{basePath, basePath}, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}

func TestLoadRunRejectsDuplicates(t *testing.T) {
	dir := t.TempDir()
	path := writeRun(t, dir, "dup.json", Run{Cases: []Case{
		{ID: "a", Passed: true, Score: 0.9},
		{ID: "a", Passed: false, Score: 0.2},
	}})
	if _, err := LoadRun(path); err == nil {
		t.Fatal("expected duplicate id error")
	}
}
