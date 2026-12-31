package doccheck

import (
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
)

// Rule is one documentation check. Rules inspect the parsed model and return
// findings; the engine fills in Rule and Path when a result leaves them empty.
type Rule interface {
	// ID is the stable rule identifier reported in findings, e.g. "doc/content".
	ID() string
	// UsesAddedLines reports whether the rule only judges lines added by the
	// diff. In diff mode the engine skips such rules for pages without any
	// added line; in --all mode every page is judged in full.
	UsesAddedLines() bool
	// Check inspects one page. Returning nil means the page is clean.
	Check(ctx *Context) []Result
}

// Context is what a rule sees for one page.
type Context struct {
	Doc    *docmodel.Doc
	Change *FileChange // nil in all mode
	Mode   Mode
	// RepoDir is the absolute repository directory. Rules that reconcile a
	// page against repository files (for example service registrations) resolve
	// them against it; rules that only inspect the page ignore it.
	RepoDir string
	// Base is the revision the diff compares against (--base); empty when the
	// diff came from a file or the run is in all mode. Rules that read
	// repository metadata as of the change base (release versions) use it.
	Base string
}

// AddedLines returns the 1-based lines the rule should judge: every line in
// all mode, the diff's added lines in diff mode (nil when none were added).
func (c *Context) AddedLines() []int {
	if c.Mode != ModeDiff {
		n := 0
		if c.Doc != nil {
			n = c.Doc.NumLines
		}
		out := make([]int, n)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	if c.Change == nil {
		return nil
	}
	return c.Change.AddedLines
}

// IsAddedLine reports whether line n is in scope. All lines are in scope in
// all mode; in diff mode only lines present in the diff's added set are.
func (c *Context) IsAddedLine(n int) bool {
	if c.Mode != ModeDiff {
		return c.Doc != nil && n >= 1 && n <= c.Doc.NumLines
	}
	return c.Change != nil && c.Change.IsAdded(n)
}

// Registry holds the rules to run in registration order.
type Registry struct {
	rules []Rule
	ids   map[string]bool
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{ids: map[string]bool{}}
}

// Register appends rules, rejecting nil rules, empty IDs and duplicates.
func (r *Registry) Register(rules ...Rule) error {
	for _, rule := range rules {
		if rule == nil {
			return fmt.Errorf("register rule: nil rule")
		}
		id := strings.TrimSpace(rule.ID())
		if id == "" {
			return fmt.Errorf("register rule: empty rule ID")
		}
		if r.ids[id] {
			return fmt.Errorf("register rule: duplicate rule ID %q", id)
		}
		r.ids[id] = true
		r.rules = append(r.rules, rule)
	}
	return nil
}

// Rules returns the registered rules in registration order.
func (r *Registry) Rules() []Rule {
	if r == nil {
		return nil
	}
	out := make([]Rule, len(r.rules))
	copy(out, r.rules)
	return out
}

// Filter returns a registry holding only the named rules, in registration
// order. Unknown, empty or duplicated IDs are rejected; an empty ids list
// returns r unchanged.
func (r *Registry) Filter(ids ...string) (*Registry, error) {
	if len(ids) == 0 {
		return r, nil
	}
	want := make(map[string]bool, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, fmt.Errorf("filter rules: empty rule ID")
		}
		if want[id] {
			continue
		}
		if r == nil || !r.ids[id] {
			return nil, fmt.Errorf("filter rules: unknown rule %q", id)
		}
		want[id] = true
	}
	out := NewRegistry()
	for _, rule := range r.rules {
		if want[rule.ID()] {
			out.ids[rule.ID()] = true
			out.rules = append(out.rules, rule)
		}
	}
	return out, nil
}
