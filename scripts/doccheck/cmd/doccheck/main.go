// Command doccheck is the standalone documentation check tool. It turns
// provider documentation pages into the docmodel, can run registered check
// rules over the whole corpus or a diff, and is wired into the documentation
// and consistency CI pipelines independently of the legacy scripts.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/rules"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "model":
		code = runModel(os.Args[2:])
	case "docs":
		code = runDocs(os.Args[2:])
	case "rules":
		code = runRules(os.Args[2:])
	case "help", "-h", "--help":
		usage()
		code = 0
	default:
		fmt.Fprintf(os.Stderr, "doccheck: unknown command %q\n", os.Args[1])
		usage()
		code = 2
	}
	os.Exit(code)
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: doccheck <command> [flags]

commands:
  model   print the parsed model or fingerprints of documentation pages
  docs    run the documentation check rules over the corpus or a diff
  rules   list the registered rules

Run "doccheck <command> -h" for the flags of one command.
`)
}

// newRegistry wires the rule set for the docs and rules commands.
func newRegistry() (*doccheck.Registry, error) {
	reg := doccheck.NewRegistry()
	if err := rules.Register(reg); err != nil {
		return nil, err
	}
	return reg, nil
}

func runModel(args []string) int {
	fs := flag.NewFlagSet("model", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", doccheck.DefaultDocsRoot, "docs root directory")
	all := fs.Bool("all", false, "model every document under --root")
	fingerprint := fs.Bool("fingerprint", false, "print <fingerprint>  <path> lines instead of JSON")
	digest := fs.Bool("digest", false, "print one digest line for every document under --root")
	writeBaseline := fs.String("write-baseline", "", "write the full-corpus golden baseline to FILE")
	baselineFile := fs.String("baseline", "", "compare the full corpus against the golden baseline in FILE")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	paths := fs.Args()
	for _, p := range paths {
		if strings.HasPrefix(p, "-") {
			fmt.Fprintf(os.Stderr, "doccheck model: flags must precede file paths (got %q)\n", p)
			return 2
		}
	}
	if *digest {
		*all = true
	}
	if !*all && len(paths) == 0 {
		*all = true
	}
	if *all && len(paths) > 0 {
		fmt.Fprintln(os.Stderr, "doccheck model: --all cannot be combined with file arguments")
		return 2
	}
	if *writeBaseline != "" && *baselineFile != "" {
		fmt.Fprintln(os.Stderr, "doccheck model: --write-baseline and --baseline are mutually exclusive")
		return 2
	}
	if (*writeBaseline != "" || *baselineFile != "") && !*all {
		fmt.Fprintln(os.Stderr, "doccheck model: --write-baseline/--baseline require --all")
		return 2
	}
	if !*all {
		code := 0
		for _, p := range paths {
			doc, err := docmodel.ParseFile(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "doccheck model: %v\n", err)
				return 2
			}
			if *fingerprint || len(paths) > 1 {
				fp, err := docmodel.Fingerprint(doc)
				if err != nil {
					fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", p, err)
					return 2
				}
				fmt.Printf("%s  %s\n", fp, filepath.ToSlash(p))
				continue
			}
			b, err := json.MarshalIndent(doc, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", p, err)
				return 2
			}
			os.Stdout.Write(append(b, '\n'))
		}
		return code
	}

	files, err := doccheck.DiscoverDocs(*root, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck model: %v\n", err)
		return 2
	}
	// Discovered paths are relative to the working directory and may climb
	// through it (e.g. an absolute --root). Resolve them against the absolute
	// directory first: relative opens break when the cwd path traverses a
	// symlink whose physical depth differs, as /var does on macOS.
	repoAbs, err := filepath.Abs(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck model: %v\n", err)
		return 2
	}
	type entry struct {
		Path        string `json:"path"`
		Fingerprint string `json:"fingerprint"`
		NumLines    int    `json:"num_lines"`
	}
	entries := make([]entry, 0, len(files))
	baselineEntries := make([]docmodel.BaselineEntry, 0, len(files))
	anomalyCounts := map[docmodel.Anomaly]int{}
	for _, p := range files {
		src, rerr := os.ReadFile(filepath.Join(repoAbs, filepath.FromSlash(p)))
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", p, rerr)
			return 2
		}
		// Keep the reported path relative to the working directory so the model
		// fingerprint does not depend on how --root was spelled.
		doc, ferr := docmodel.Parse(filepath.ToSlash(p), src)
		if ferr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", p, ferr)
			return 2
		}
		fp, ferr := docmodel.Fingerprint(doc)
		if ferr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", p, ferr)
			return 2
		}
		entries = append(entries, entry{Path: p, Fingerprint: fp, NumLines: doc.NumLines})
		baselineEntries = append(baselineEntries, docmodel.BaselineEntry{Fingerprint: fp, Path: p})
		for _, a := range docmodel.Anomalies(doc) {
			anomalyCounts[a]++
		}
	}
	digestHex := docmodel.DigestEntries(baselineEntries)
	if *baselineFile != "" {
		raw, rerr := os.ReadFile(*baselineFile)
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %v\n", rerr)
			return 2
		}
		base, perr := docmodel.ParseBaseline(string(raw))
		if perr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %s: %v\n", *baselineFile, perr)
			return 2
		}
		diff := docmodel.CompareBaseline(base, baselineEntries, anomalyCounts)
		fmt.Print(diff.Report())
		if diff.Empty() {
			return 0
		}
		return 1
	}
	if *writeBaseline != "" {
		text := docmodel.FormatBaseline(filepath.ToSlash(*root), gitCommit(), baselineEntries, anomalyCounts)
		if werr := os.WriteFile(*writeBaseline, []byte(text), 0o644); werr != nil {
			fmt.Fprintf(os.Stderr, "doccheck model: %v\n", werr)
			return 2
		}
		fmt.Printf("%s  %s\n", digestHex, filepath.ToSlash(*writeBaseline))
		return 0
	}
	if *digest {
		fmt.Printf("%s  %s\n", digestHex, filepath.ToSlash(*root))
		return 0
	}
	if *fingerprint {
		for _, e := range entries {
			fmt.Printf("%s  %s\n", e.Fingerprint, e.Path)
		}
		return 0
	}
	out := struct {
		Root    string  `json:"root"`
		Files   int     `json:"files"`
		Digest  string  `json:"digest"`
		Entries []entry `json:"entries"`
	}{
		Root:    filepath.ToSlash(*root),
		Files:   len(entries),
		Digest:  digestHex,
		Entries: entries,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck model: %v\n", err)
		return 2
	}
	os.Stdout.Write(append(b, '\n'))
	return 0
}

// gitCommit returns the short HEAD commit recorded in a baseline header, or
// an empty string when git is unavailable.
func gitCommit() string {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ruleList collects repeatable --rule flags. Each value may name one rule or
// a comma-separated list of rule IDs.
type ruleList []string

func (r *ruleList) String() string { return strings.Join(*r, ",") }

func (r *ruleList) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("empty rule ID")
		}
		*r = append(*r, part)
	}
	return nil
}

func runDocs(args []string) int {
	fs := flag.NewFlagSet("docs", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", doccheck.DefaultDocsRoot, "docs root relative to the repository")
	all := fs.Bool("all", false, "check every document under --root")
	base := fs.String("base", "", "base revision for diff mode")
	head := fs.String("head", "", "head revision for diff mode")
	diffFile := fs.String("diff", "", "unified diff file for diff mode")
	jsonOut := fs.Bool("json", false, "emit a JSON report")
	var ruleIDs ruleList
	fs.Var(&ruleIDs, "rule", "limit the run to this rule ID (repeatable, comma-separated)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "doccheck docs: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	opts := doccheck.Options{Root: *root, Base: *base, Head: *head, DiffFile: *diffFile}
	switch {
	case *all && (*diffFile != "" || *base != "" || *head != ""):
		fmt.Fprintln(os.Stderr, "doccheck docs: --all cannot be combined with --diff/--base/--head")
		return 2
	case *all:
		opts.Mode = doccheck.ModeAll
	case *diffFile != "" || *base != "" || *head != "":
		opts.Mode = doccheck.ModeDiff
	default:
		opts.Mode = doccheck.ModeAll
	}
	reg, err := newRegistry()
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck docs: %v\n", err)
		return 2
	}
	reg, err = reg.Filter(ruleIDs...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck docs: %v\n", err)
		return 2
	}
	rep, err := doccheck.Run(reg, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck docs: %v\n", err)
		return 2
	}
	if *jsonOut {
		if err := doccheck.WriteJSON(os.Stdout, rep); err != nil {
			fmt.Fprintf(os.Stderr, "doccheck docs: %v\n", err)
			return 2
		}
	} else {
		doccheck.WriteText(os.Stdout, rep)
	}
	return doccheck.ExitCode(rep)
}

func runRules(args []string) int {
	fs := flag.NewFlagSet("rules", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	reg, err := newRegistry()
	if err != nil {
		fmt.Fprintf(os.Stderr, "doccheck rules: %v\n", err)
		return 2
	}
	rules := reg.Rules()
	if len(rules) == 0 {
		fmt.Println("doccheck rules: none registered")
		return 0
	}
	for _, r := range rules {
		fmt.Printf("%s\tuses_added_lines=%t\n", r.ID(), r.UsesAddedLines())
	}
	return 0
}
