// Package doccheck is the documentation check engine: it discovers pages,
// resolves the scope to check (whole corpus or diff), hands each parsed page
// to the registered rules and reports their findings.
//
// The engine knows nothing about specific checks. Rules own their verdicts;
// the engine owns file selection, diff bookkeeping and the report protocol,
// so two CI pipelines (documentation checks and provider consistency) can
// share the model and rules while running and failing independently.
package doccheck

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// Severity classifies a finding.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Result is one finding. Path is relative to the repository root and Line is
// 1-based; Line 0 means the finding applies to the page as a whole.
type Result struct {
	Rule     string   `json:"rule"`
	Path     string   `json:"path"`
	Line     int      `json:"line,omitempty"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

// Summary is the report's accounting. FilesDiscovered = FilesSkipped +
// FilesInScope when every in-scope page is discovered on disk; FilesInScope =
// FilesChecked + FilesFailed.
type Summary struct {
	Rules           int `json:"rules"`
	FilesDiscovered int `json:"files_discovered"`
	FilesInScope    int `json:"files_in_scope"`
	FilesChecked    int `json:"files_checked"`
	FilesSkipped    int `json:"files_skipped"`
	FilesFailed     int `json:"files_failed"`
	Errors          int `json:"errors"`
	Warnings        int `json:"warnings"`
	Infos           int `json:"infos"`
}

// Report is the machine-readable result of one engine run.
type Report struct {
	Mode    Mode     `json:"mode"`
	Results []Result `json:"results"`
	Summary Summary  `json:"summary"`
}

// finalize sorts results and recounts severities. Counts are derived from the
// sorted result list so they can never drift from it.
func (r *Report) finalize() {
	if r.Results == nil {
		r.Results = []Result{}
	}
	sort.SliceStable(r.Results, func(i, j int) bool {
		a, b := r.Results[i], r.Results[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		return a.Message < b.Message
	})
	r.Summary.Errors, r.Summary.Warnings, r.Summary.Infos = 0, 0, 0
	for _, res := range r.Results {
		switch res.Severity {
		case SeverityWarning:
			r.Summary.Warnings++
		case SeverityInfo:
			r.Summary.Infos++
		default:
			r.Summary.Errors++
		}
	}
}

// ExitCode maps a report to the process exit code: 0 when no error-level
// result exists, 1 otherwise. Usage and input errors are reported by the
// caller as exit code 2.
func ExitCode(r *Report) int {
	if r == nil {
		return 2
	}
	if r.Summary.Errors > 0 {
		return 1
	}
	return 0
}

// WriteText writes the human-readable report: one line per finding followed
// by the summary line.
func WriteText(w io.Writer, r *Report) {
	for _, res := range r.Results {
		if res.Line > 0 {
			fmt.Fprintf(w, "%s:%d: %s [%s] %s\n", res.Path, res.Line, res.Severity, res.Rule, res.Message)
		} else {
			fmt.Fprintf(w, "%s: %s [%s] %s\n", res.Path, res.Severity, res.Rule, res.Message)
		}
	}
	s := r.Summary
	fmt.Fprintf(w, "doccheck summary: mode=%s rules=%d discovered=%d in_scope=%d checked=%d skipped=%d failed=%d errors=%d warnings=%d infos=%d\n",
		r.Mode, s.Rules, s.FilesDiscovered, s.FilesInScope, s.FilesChecked, s.FilesSkipped, s.FilesFailed,
		s.Errors, s.Warnings, s.Infos)
}

// WriteJSON writes the report as indented JSON with a trailing newline.
func WriteJSON(w io.Writer, r *Report) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if _, err := w.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}
