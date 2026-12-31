// Command doccheck-consistency runs the provider consistency gate as a
// standalone CLI: it prefers the real provider registration (framework type
// names from the runtime registry and the SDKv2 provider maps) and compares
// every touched entity's docs against its schema. It is designed to run as its
// own CI job, independent of the documentation format rules.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/consistency"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/providerowner"
)

func main() {
	fs := flag.NewFlagSet("doccheck-consistency", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	all := fs.Bool("all", false, "check every documentation page instead of a diff")
	base := fs.String("base", "", "base revision for diff mode")
	head := fs.String("head", "", "head revision for diff mode")
	diffFile := fs.String("diff", "", "unified diff file for diff mode")
	jsonOut := fs.Bool("json", false, "emit a JSON report")
	semantic := fs.Bool("semantic", false, "enable semantic reconciliation (defaults, timeouts, value domains) as warnings")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "doccheck-consistency: unexpected arguments: %v\n", fs.Args())
		os.Exit(2)
	}
	opts := consistency.Options{Base: *base, Head: *head, DiffFile: *diffFile, Semantic: *semantic}
	switch {
	case *all && (*diffFile != "" || *base != "" || *head != ""):
		fmt.Fprintln(os.Stderr, "doccheck-consistency: --all cannot be combined with --diff/--base/--head")
		os.Exit(2)
	case *all:
		opts.Mode = doccheck.ModeAll
	case *diffFile != "" || *base != "" || *head != "":
		opts.Mode = doccheck.ModeDiff
	default:
		opts.Mode = doccheck.ModeAll
	}
	rep, err := consistency.Run(providerowner.Owner(), opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck-consistency: %v\n", err)
		os.Exit(2)
	}
	if *jsonOut {
		if err := consistency.WriteJSON(os.Stdout, rep); err != nil {
			fmt.Fprintf(os.Stderr, "doccheck-consistency: %v\n", err)
			os.Exit(2)
		}
	} else {
		consistency.WriteText(os.Stdout, rep)
	}
	os.Exit(consistency.ExitCode(rep))
}
