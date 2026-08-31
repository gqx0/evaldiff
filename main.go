package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageLine = "usage: evaldiff base.json new.json [--threshold 0.02] [--json]"

var errHelp = errors.New("help requested")

type options struct {
	basePath  string
	newPath   string
	threshold float64
	jsonOut   bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprintln(stdout, usageLine)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		fmt.Fprintln(stderr, usageLine)
		return 2
	}
	base, err := LoadRun(opts.basePath)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}
	next, err := LoadRun(opts.newPath)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}
	report := Compare(base, next, opts.threshold)
	if opts.jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(stderr, "evaldiff:", err)
			return 2
		}
	} else {
		RenderText(stdout, report)
	}
	if report.HasRegressions() {
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	opts := options{threshold: 0.02}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--json":
			opts.jsonOut = true
		case arg == "--threshold":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--threshold needs a value")
			}
			i++
			v, err := parseThreshold(args[i])
			if err != nil {
				return opts, err
			}
			opts.threshold = v
		case strings.HasPrefix(arg, "--threshold="):
			v, err := parseThreshold(strings.TrimPrefix(arg, "--threshold="))
			if err != nil {
				return opts, err
			}
			opts.threshold = v
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		return opts, fmt.Errorf("expected 2 run files, got %d", len(positional))
	}
	opts.basePath = positional[0]
	opts.newPath = positional[1]
	return opts, nil
}

func parseThreshold(raw string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid threshold %q", raw)
	}
	if v < 0 {
		return 0, fmt.Errorf("threshold must be zero or greater")
	}
	return v, nil
}
