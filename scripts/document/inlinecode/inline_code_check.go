// Inline-code highlighting gate for the generated documentation.
//
// house style (provider-resource-review R8.6 and the docs skill) requires every
// value, enum member and attribute name in an attribute description to be set
// in inline code: "Defaults to `x`", "Valid values: `a`, `b`". Stock pages
// therefore carry thousands of unhighlighted values, so this checker judges
// the ADDED LINES of a unified diff only - the increment, never the history.
//
// Sample code is out of scope. A fenced block quotes values because its
// language requires quotes, and rewriting them to backticks would break the
// example: the checker therefore tracks fence state and judges prose only.
//
// The check itself lives in the doc/inline-code rule of the doccheck
// toolchain; this command keeps the legacy -diff CLI and its output shape.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/rules"
)

// houseStyle is the guidance printed with the findings. It states the three
// shapes the checker judges and nothing else: an author who never read the
// documentation skill should be able to fix the page from this output alone.
const houseStyle = "House style for attribute descriptions (docs skill R8.6):\n" +
	"  Default value: `false`        values in backticks, never bare or quoted\n" +
	"  Valid values: `HTTP`, `TCP`\n" +
	"  The `vpc_list` block ...      attribute names in backticks too"

func main() {
	diffPath := flag.String("diff", "", "unified diff file produced by git diff")
	flag.Parse()

	if *diffPath == "" {
		fmt.Fprintln(os.Stderr, "usage: inline_code_check -diff <unified-diff-file>")
		os.Exit(2)
	}
	reg := doccheck.NewRegistry()
	if err := reg.Register(rules.InlineCode{}); err != nil {
		fmt.Fprintf(os.Stderr, "inline_code_check: %v\n", err)
		os.Exit(2)
	}
	rep, err := doccheck.Run(reg, doccheck.Options{
		Mode:     doccheck.ModeDiff,
		Root:     doccheck.DefaultDocsRoot,
		RepoDir:  ".",
		DiffFile: *diffPath,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse diff: %v\n", err)
		os.Exit(2)
	}
	for _, res := range rep.Results {
		fmt.Printf("%s:%d: %s\n", res.Path, res.Line, res.Message)
		if text := lineText(res.Path, res.Line); text != "" {
			fmt.Printf("    %s\n", text)
		}
	}
	if len(rep.Results) > 0 {
		fmt.Printf("Inline-code check failed: %d finding(s) on added lines.\n\n%s\n", len(rep.Results), houseStyle)
		os.Exit(1)
	}
	fmt.Println("Inline-code check passed: no unhighlighted values on added lines.")
}

// lineText returns the head-revision content of one line for the finding
// excerpt, or an empty string when the page or line cannot be read.
func lineText(path string, line int) string {
	if line <= 0 {
		return ""
	}
	data, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if line > len(lines) {
		return ""
	}
	return strings.TrimRight(lines[line-1], "\r")
}
