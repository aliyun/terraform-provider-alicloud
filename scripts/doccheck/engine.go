package doccheck

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/docmodel"
)

// Options configures one engine run.
type Options struct {
	// Mode selects all-pages or diff scope. Empty means diff when a diff input
	// is supplied, all otherwise.
	Mode Mode
	// Root is the documentation root. Relative paths are resolved against
	// RepoDir; absolute paths must still live inside RepoDir. Empty means
	// DefaultDocsRoot.
	Root string
	// RepoDir is the repository working directory; empty means the process
	// working directory. Reported paths are relative to it.
	RepoDir string
	// Base and Head select diff mode by running git diff Base Head.
	Base string
	Head string
	// DiffFile selects diff mode from a pre-generated unified diff file.
	DiffFile string
	// Files selects an explicit list of documentation pages, each judged in
	// full (all mode). Paths may be relative to RepoDir or absolute inside it.
	// It cannot be combined with diff inputs.
	Files []string
}

// Run discovers pages, resolves scope, parses every in-scope page and runs
// the registered rules. Setup errors (bad options, unreadable diff, failed
// git invocation) return an error; per-page read/parse failures are reported
// as error results and counted as failed files.
func Run(reg *Registry, opts Options) (*Report, error) {
	mode, err := resolveMode(opts)
	if err != nil {
		return nil, err
	}
	repoAbs, rootAbs, rootRel, err := resolveRoots(opts)
	if err != nil {
		return nil, err
	}
	if !validRootRel(rootRel) {
		return nil, fmt.Errorf("docs root %q is outside repository directory %q", rootAbs, repoAbs)
	}
	var files []string
	if len(opts.Files) > 0 {
		files, err = normalizeFiles(opts.Files, repoAbs)
		if err != nil {
			return nil, err
		}
	} else {
		files, err = discoverAbs(rootAbs, repoAbs)
		if err != nil {
			return nil, fmt.Errorf("discover docs: %w", err)
		}
	}
	var changes []FileChange
	if mode == ModeDiff {
		changes, err = loadChanges(opts, repoAbs, rootRel)
		if err != nil {
			return nil, err
		}
	}

	rep := &Report{Mode: mode, Results: []Result{}}
	rules := reg.Rules()
	rep.Summary.Rules = len(rules)
	rep.Summary.FilesDiscovered = len(files)

	inScope := files
	changesByPath := map[string]*FileChange{}
	if mode == ModeDiff {
		inScope = make([]string, 0, len(changes))
		for i := range changes {
			c := &changes[i]
			if !underRoot(c.Path, rootRel) || !isDocPath(c.Path) {
				continue
			}
			if c.Status == StatusDeleted {
				continue
			}
			changesByPath[c.Path] = c
			inScope = append(inScope, c.Path)
		}
		sort.Strings(inScope)
	}

	scopeSet := make(map[string]bool, len(inScope))
	for _, p := range inScope {
		scopeSet[p] = true
	}
	for _, p := range files {
		if !scopeSet[p] {
			rep.Summary.FilesSkipped++
		}
	}
	rep.Summary.FilesInScope = len(inScope)

	for _, path := range inScope {
		abs, jerr := joinUnderRepo(repoAbs, path)
		if jerr != nil {
			rep.Summary.FilesFailed++
			rep.Results = append(rep.Results, Result{
				Rule:     "doc/read",
				Path:     path,
				Severity: SeverityError,
				Message:  jerr.Error(),
			})
			continue
		}
		src, rerr := os.ReadFile(abs)
		if rerr != nil {
			rep.Summary.FilesFailed++
			rep.Results = append(rep.Results, Result{
				Rule:     "doc/read",
				Path:     path,
				Severity: SeverityError,
				Message:  rerr.Error(),
			})
			continue
		}
		doc, perr := docmodel.Parse(path, src)
		if perr != nil {
			rep.Summary.FilesFailed++
			rep.Results = append(rep.Results, Result{
				Rule:     "doc/parse",
				Path:     path,
				Severity: SeverityError,
				Message:  perr.Error(),
			})
			continue
		}
		rep.Summary.FilesChecked++
		ctx := &Context{Doc: doc, Change: changesByPath[path], Mode: mode, RepoDir: repoAbs, Base: opts.Base}
		for _, rule := range rules {
			if mode == ModeDiff && rule.UsesAddedLines() && !ctx.Change.HasAddedLines() {
				continue
			}
			for _, res := range rule.Check(ctx) {
				if res.Rule == "" {
					res.Rule = rule.ID()
				}
				if res.Path == "" {
					res.Path = path
				}
				if res.Severity == "" {
					res.Severity = SeverityError
				}
				rep.Results = append(rep.Results, res)
			}
		}
	}
	rep.finalize()
	return rep, nil
}

func resolveMode(opts Options) (Mode, error) {
	hasDiff := opts.DiffFile != "" || opts.Base != "" || opts.Head != ""
	if len(opts.Files) > 0 {
		if hasDiff {
			return "", fmt.Errorf("file list cannot be combined with diff inputs (--diff, --base, --head)")
		}
		if opts.Mode != "" && opts.Mode != ModeAll {
			return "", fmt.Errorf("mode %q cannot be combined with an explicit file list", opts.Mode)
		}
		return ModeAll, nil
	}
	mode := opts.Mode
	switch mode {
	case "":
		if hasDiff {
			mode = ModeDiff
		} else {
			mode = ModeAll
		}
	case ModeAll:
		if hasDiff {
			return "", fmt.Errorf("mode all cannot be combined with diff inputs (--diff, --base, --head)")
		}
	case ModeDiff:
	default:
		return "", fmt.Errorf("unknown mode %q", mode)
	}
	if mode == ModeDiff && opts.DiffFile != "" && (opts.Base != "" || opts.Head != "") {
		return "", fmt.Errorf("diff inputs are mutually exclusive: use --diff FILE or --base/--head")
	}
	return mode, nil
}

// resolveRoots returns the absolute repository directory, the absolute docs
// root and the docs root relative to the repository (slash form, "." when the
// repository itself is the root).
func resolveRoots(opts Options) (repoAbs, rootAbs, rootRel string, err error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		repoDir = "."
	}
	repoAbs, err = filepath.Abs(repoDir)
	if err != nil {
		return "", "", "", fmt.Errorf("resolve repository dir: %w", err)
	}
	root := opts.Root
	if root == "" {
		root = DefaultDocsRoot
	}
	rootAbs = filepath.FromSlash(root)
	if !filepath.IsAbs(rootAbs) {
		rootAbs = filepath.Join(repoAbs, rootAbs)
	}
	rootAbs, err = filepath.Abs(rootAbs)
	if err != nil {
		return "", "", "", fmt.Errorf("resolve docs root: %w", err)
	}
	rel, rerr := filepath.Rel(repoAbs, rootAbs)
	if rerr != nil {
		return "", "", "", fmt.Errorf("relate docs root to repository: %w", rerr)
	}
	return repoAbs, rootAbs, filepath.ToSlash(rel), nil
}

func validRootRel(rootRel string) bool {
	if rootRel == "." {
		return true
	}
	if rootRel == "" || rootRel == ".." || strings.HasPrefix(rootRel, "../") || filepath.IsAbs(rootRel) {
		return false
	}
	return true
}

func underRoot(path, rootRel string) bool {
	if rootRel == "." || rootRel == "" {
		return true
	}
	return path == rootRel || strings.HasPrefix(path, rootRel+"/")
}

// joinUnderRepo resolves a slash path from a diff against repoAbs, refusing
// paths that would escape the repository directory.
func joinUnderRepo(repoAbs, rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes repository", rel)
	}
	return filepath.Join(repoAbs, clean), nil
}

// normalizeFiles converts explicit page arguments to unique slash paths
// relative to repoAbs, sorted, refusing paths that escape the repository.
func normalizeFiles(inputs []string, repoAbs string) ([]string, error) {
	seen := make(map[string]bool, len(inputs))
	out := make([]string, 0, len(inputs))
	for _, raw := range inputs {
		p := strings.TrimSpace(raw)
		if p == "" {
			return nil, fmt.Errorf("empty documentation path")
		}
		clean := filepath.Clean(filepath.FromSlash(p))
		if filepath.IsAbs(clean) {
			rel, err := filepath.Rel(repoAbs, clean)
			if err != nil {
				return nil, fmt.Errorf("path %q: %w", raw, err)
			}
			clean = rel
		}
		rel := filepath.ToSlash(clean)
		if _, err := joinUnderRepo(repoAbs, rel); err != nil {
			return nil, err
		}
		if rel == "." {
			return nil, fmt.Errorf("path %q is not a documentation page", raw)
		}
		if !seen[rel] {
			seen[rel] = true
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out, nil
}

func loadChanges(opts Options, repoAbs, rootRel string) ([]FileChange, error) {
	data, err := diffData(opts, repoAbs, rootRel)
	if err != nil {
		return nil, err
	}
	return ParseUnifiedDiff(data)
}

// LoadDiff loads the repository-wide unified diff selected by opts: either
// the pre-generated DiffFile or `git diff Base Head`. Unlike the engine's
// diff scoping it applies no pathspec, so callers judging code and
// documentation together (the consistency check) see every changed file.
func LoadDiff(opts Options) ([]FileChange, error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		repoDir = "."
	}
	repoAbs, err := filepath.Abs(repoDir)
	if err != nil {
		return nil, fmt.Errorf("resolve repository dir: %w", err)
	}
	data, err := diffData(opts, repoAbs, "")
	if err != nil {
		return nil, err
	}
	return ParseUnifiedDiff(data)
}

// diffData returns the raw unified diff bytes for opts. A non-empty pathspec
// restricts a git diff to one directory; an empty pathspec covers the whole
// repository.
func diffData(opts Options, repoAbs, pathspec string) ([]byte, error) {
	switch {
	case opts.DiffFile != "":
		b, err := os.ReadFile(opts.DiffFile)
		if err != nil {
			return nil, fmt.Errorf("read diff %s: %w", opts.DiffFile, err)
		}
		return b, nil
	case opts.Base != "" && opts.Head != "":
		args := []string{
			"diff", "--no-color", "--no-ext-diff", "--unified=0", "--find-renames",
			opts.Base, opts.Head,
		}
		if pathspec != "" && pathspec != "." {
			args = append(args, "--", pathspec)
		}
		cmd := exec.Command("git", args...)
		cmd.Dir = repoAbs
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = err.Error()
			}
			return nil, fmt.Errorf("git diff %s..%s: %s", opts.Base, opts.Head, msg)
		}
		return stdout.Bytes(), nil
	default:
		return nil, fmt.Errorf("diff mode requires --diff FILE or both --base and --head")
	}
}
