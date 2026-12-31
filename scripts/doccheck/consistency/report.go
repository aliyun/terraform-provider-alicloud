package consistency

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

// RuleID is the rule identifier stamped on every finding.
const RuleID = "doc/consistency"

// Summary is the consistency run accounting. It keeps the legacy gate's
// counters so the exit decision and the summary line can be compared against
// the old tool; Failed always equals len(FailedNames).
type Summary struct {
	Entities         int      `json:"entities"`
	Compared         int      `json:"compared"`
	Passed           int      `json:"passed"`
	Failed           int      `json:"failed"`
	FrameworkChecked int      `json:"framework_checked"`
	DocsUnreadable   int      `json:"docs_unreadable"`
	SchemaUnreadable int      `json:"schema_unreadable"`
	Unresolved       int      `json:"unresolved"`
	Duplicates       int      `json:"duplicates"`
	Semantic         int      `json:"semantic"`
	Errors           int      `json:"errors"`
	Warnings         int      `json:"warnings"`
	FailedNames      []string `json:"failed_names"`
}

// Report is the machine-readable result of one consistency run.
type Report struct {
	Mode    doccheck.Mode     `json:"mode"`
	Results []doccheck.Result `json:"results"`
	Summary Summary           `json:"summary"`
}

// finalize sorts the findings deterministically, recounts severities and
// derives Failed from the entity list so the two can never drift.
func (r *Report) finalize() {
	if r.Results == nil {
		r.Results = []doccheck.Result{}
	}
	if r.Summary.FailedNames == nil {
		r.Summary.FailedNames = []string{}
	}
	sort.SliceStable(r.Results, func(i, j int) bool {
		a, b := r.Results[i], r.Results[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		if a.Message != b.Message {
			return a.Message < b.Message
		}
		return a.Rule < b.Rule
	})
	r.Summary.Errors, r.Summary.Warnings = 0, 0
	for _, res := range r.Results {
		if res.Severity == doccheck.SeverityWarning {
			r.Summary.Warnings++
			continue
		}
		r.Summary.Errors++
	}
	r.Summary.Failed = len(r.Summary.FailedNames)
}

// ExitCode maps a report to the process exit code: 0 when no entity failed
// and no error result exists, 1 otherwise; a nil report is a usage error (2).
func ExitCode(r *Report) int {
	if r == nil {
		return 2
	}
	if r.Summary.Failed > 0 || r.Summary.Errors > 0 {
		return 1
	}
	return 0
}

// WriteText writes the human-readable report: one line per finding, the
// summary line, the duplicate aggregate (when any) and the failed entity list.
func WriteText(w io.Writer, r *Report) {
	for _, res := range r.Results {
		if res.Line > 0 {
			fmt.Fprintf(w, "%s:%d: %s [%s] %s\n", res.Path, res.Line, res.Severity, res.Rule, res.Message)
		} else {
			fmt.Fprintf(w, "%s: %s [%s] %s\n", res.Path, res.Severity, res.Rule, res.Message)
		}
	}
	s := r.Summary
	fmt.Fprintf(w, "doccheck-consistency summary: mode=%s entities=%d compared=%d passed=%d failed=%d framework=%d docs_unreadable=%d schema_unreadable=%d unresolved=%d duplicates=%d errors=%d warnings=%d\n",
		r.Mode, s.Entities, s.Compared, s.Passed, s.Failed, s.FrameworkChecked, s.DocsUnreadable, s.SchemaUnreadable, s.Unresolved, s.Duplicates, s.Errors, s.Warnings)
	if s.Duplicates > 0 {
		fmt.Fprintf(w, "warning: %d attribute(s) are documented in both the `## Argument Reference` and the `## Attributes Reference`; remove them from the latter\n", s.Duplicates)
	}
	if len(s.FailedNames) > 0 {
		fmt.Fprintf(w, "failed entities: %s\n", strings.Join(s.FailedNames, ", "))
	}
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
