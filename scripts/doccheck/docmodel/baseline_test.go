package docmodel

import (
	"reflect"
	"strings"
	"testing"
)

func TestAnomaliesCleanDoc(t *testing.T) {
	doc, err := Parse("clean.markdown", []byte("---\ntitle: clean\n---\n\n# Clean Page\n\n## Argument Reference\n\nSome text.\n\n```hcl\nresource \"alicloud_x\" \"a\" {}\n```\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := Anomalies(doc); len(got) != 0 {
		t.Errorf("Anomalies = %v, want none", got)
	}
}

func TestAnomaliesMissingFrontmatter(t *testing.T) {
	doc, err := Parse("no-fm.markdown", []byte("# Title Only\n\n## Section\n\nText.\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []Anomaly{AnomalyMissingFrontmatter}
	if got := Anomalies(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("Anomalies = %v, want %v", got, want)
	}
}

func TestAnomaliesMissingTitleAndSections(t *testing.T) {
	doc, err := Parse("no-headings.markdown", []byte("---\ntitle: bare\n---\n\njust prose\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []Anomaly{AnomalyMissingTitle, AnomalyNoSections}
	if got := Anomalies(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("Anomalies = %v, want %v", got, want)
	}
}

func TestAnomaliesUnclosedFence(t *testing.T) {
	doc, err := Parse("unclosed.markdown", []byte("---\ntitle: fence\n---\n\n# Page\n\n```hcl\nresource \"alicloud_x\" \"a\" {}\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []Anomaly{AnomalyUnclosedFence}
	if got := Anomalies(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("Anomalies = %v, want %v", got, want)
	}
}

func TestBaselineFormatParseRoundTrip(t *testing.T) {
	entries := []BaselineEntry{
		{Fingerprint: strings.Repeat("a", 64), Path: "website/docs/r/a.html.markdown"},
		{Fingerprint: strings.Repeat("b", 64), Path: "website/docs/r/b.html.markdown"},
	}
	anomalies := map[Anomaly]int{AnomalyMissingTitle: 2}
	text := FormatBaseline("website/docs", "abc1234", entries, anomalies)
	base, err := ParseBaseline(text)
	if err != nil {
		t.Fatalf("ParseBaseline: %v", err)
	}
	if base.Root != "website/docs" || base.Commit != "abc1234" {
		t.Errorf("header = root %q commit %q", base.Root, base.Commit)
	}
	if base.Files != 2 {
		t.Errorf("Files = %d, want 2", base.Files)
	}
	if base.Digest != DigestEntries(entries) {
		t.Errorf("Digest = %q, want %q", base.Digest, DigestEntries(entries))
	}
	if !reflect.DeepEqual(base.Entries, entries) {
		t.Errorf("Entries = %+v, want %+v", base.Entries, entries)
	}
	if base.Anomalies[AnomalyMissingTitle] != 2 || base.Anomalies[AnomalyNoSections] != 0 {
		t.Errorf("Anomalies = %v", base.Anomalies)
	}
}

func TestParseBaselineErrors(t *testing.T) {
	for name, text := range map[string]string{
		"malformed-entry": "abc\n",
		"bad-files":       "# files: nope\n",
		"bad-anomaly":     "# anomaly: missing-title\n",
		"bad-count":       "# anomaly: missing-title many\n",
	} {
		if _, err := ParseBaseline(text); err == nil {
			t.Errorf("%s: ParseBaseline accepted %q", name, text)
		}
	}
}

func TestCompareBaselineNoDrift(t *testing.T) {
	entries := []BaselineEntry{
		{Fingerprint: strings.Repeat("a", 64), Path: "website/docs/r/a.html.markdown"},
	}
	anomalies := map[Anomaly]int{}
	base, err := ParseBaseline(FormatBaseline("website/docs", "", entries, anomalies))
	if err != nil {
		t.Fatalf("ParseBaseline: %v", err)
	}
	diff := CompareBaseline(base, entries, anomalies)
	if !diff.Empty() {
		t.Errorf("diff not empty: %s", diff.Report())
	}
	if got := diff.Report(); !strings.HasPrefix(got, "baseline ok: 1 files, digest ") {
		t.Errorf("Report = %q", got)
	}
}

func TestCompareBaselineDrift(t *testing.T) {
	base, err := ParseBaseline(FormatBaseline("website/docs", "c1", []BaselineEntry{
		{Fingerprint: "old-a", Path: "website/docs/r/a.html.markdown"},
		{Fingerprint: "old-b", Path: "website/docs/r/b.html.markdown"},
	}, map[Anomaly]int{AnomalyMissingTitle: 0}))
	if err != nil {
		t.Fatalf("ParseBaseline: %v", err)
	}
	cur := []BaselineEntry{
		{Fingerprint: "new-a", Path: "website/docs/r/a.html.markdown"},
		{Fingerprint: "c", Path: "website/docs/r/c.html.markdown"},
	}
	diff := CompareBaseline(base, cur, map[Anomaly]int{AnomalyMissingTitle: 1})
	if diff.Empty() {
		t.Fatal("diff reported empty")
	}
	if len(diff.Changed) != 1 || diff.Changed[0].Path != "website/docs/r/a.html.markdown" ||
		diff.Changed[0].Baseline != "old-a" || diff.Changed[0].Current != "new-a" {
		t.Errorf("Changed = %+v", diff.Changed)
	}
	if len(diff.Added) != 1 || diff.Added[0].Path != "website/docs/r/c.html.markdown" {
		t.Errorf("Added = %+v", diff.Added)
	}
	if len(diff.Removed) != 1 || diff.Removed[0].Path != "website/docs/r/b.html.markdown" {
		t.Errorf("Removed = %+v", diff.Removed)
	}
	if len(diff.Anomalies) != 1 || diff.Anomalies[0] != (AnomalyCount{Anomaly: AnomalyMissingTitle, Baseline: 0, Current: 1}) {
		t.Errorf("Anomalies = %+v", diff.Anomalies)
	}
	report := diff.Report()
	for _, want := range []string{
		"baseline drift: 1 added, 1 removed, 1 changed, 1 anomaly changes",
		"added    website/docs/r/c.html.markdown",
		"removed  website/docs/r/b.html.markdown",
		"changed  website/docs/r/a.html.markdown",
		"anomaly  missing-title: 0 -> 1",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("Report missing %q:\n%s", want, report)
		}
	}
}
