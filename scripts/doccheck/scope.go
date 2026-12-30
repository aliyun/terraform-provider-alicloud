package doccheck

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// DefaultDocsRoot is the documentation directory relative to the repository
// root.
const DefaultDocsRoot = "website/docs"

// Mode selects how the engine decides which pages and lines are in scope.
type Mode string

const (
	// ModeAll judges every documentation page under the root in full.
	ModeAll Mode = "all"
	// ModeDiff judges only pages touched by a unified diff; rules that declare
	// UsesAddedLines receive the added lines.
	ModeDiff Mode = "diff"
)

// ChangeStatus is the change kind of one file in a unified diff.
type ChangeStatus string

const (
	StatusAdded    ChangeStatus = "added"
	StatusModified ChangeStatus = "modified"
	StatusDeleted  ChangeStatus = "deleted"
	StatusRenamed  ChangeStatus = "renamed"
	StatusCopied   ChangeStatus = "copied"
)

// FileChange is one file entry parsed from a unified diff. Path is the path
// at the head revision (the new path for renames); OldPath is set for
// renames, copies and deletions. AddedLines and RemovedLines are 1-based line
// numbers in the head and base revisions respectively. RemovedTexts holds the
// content of the removed lines without the leading '-' so rules can inspect
// what a diff removed, aligned index by index with RemovedLines.
type FileChange struct {
	Path         string       `json:"path"`
	OldPath      string       `json:"old_path,omitempty"`
	Status       ChangeStatus `json:"status"`
	AddedLines   []int        `json:"added_lines,omitempty"`
	RemovedLines []int        `json:"removed_lines,omitempty"`
	RemovedTexts []string     `json:"removed_texts,omitempty"`
}

// IsAdded reports whether line is one of the added lines.
func (c *FileChange) IsAdded(line int) bool {
	if c == nil {
		return false
	}
	i := sort.SearchInts(c.AddedLines, line)
	return i < len(c.AddedLines) && c.AddedLines[i] == line
}

// HasAddedLines reports whether the change added at least one line.
func (c *FileChange) HasAddedLines() bool {
	return c != nil && len(c.AddedLines) > 0
}

var hunkHeaderRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// ParseUnifiedDiff parses `git diff` or plain unified diff text into file
// changes. An empty diff yields no changes and no error; text that is not a
// unified diff, a malformed hunk header or a truncated hunk is an error.
func ParseUnifiedDiff(data []byte) ([]FileChange, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		// Drop the empty element produced by the final newline; inside a hunk an
		// empty line is a context line, not an end-of-input marker.
		lines = lines[:len(lines)-1]
	}

	var changes []*FileChange
	var cur *FileChange
	fromGitHeader := false
	inHunk := false
	oldLine, newLine, oldRemain, newRemain := 0, 0, 0, 0
	sawStructure := false

	startChange := func() *FileChange {
		c := &FileChange{Status: StatusModified}
		changes = append(changes, c)
		cur = c
		return c
	}

	for i, line := range lines {
		if inHunk {
			if oldRemain > 0 || newRemain > 0 {
				if strings.HasPrefix(line, `\`) {
					continue
				}
				switch {
				case strings.HasPrefix(line, "+"):
					if newRemain == 0 {
						return nil, fmt.Errorf("diff line %d: added line beyond hunk count", i+1)
					}
					cur.AddedLines = append(cur.AddedLines, newLine)
					newLine++
					newRemain--
					continue
				case strings.HasPrefix(line, "-"):
					if oldRemain == 0 {
						return nil, fmt.Errorf("diff line %d: removed line beyond hunk count", i+1)
					}
					cur.RemovedLines = append(cur.RemovedLines, oldLine)
					cur.RemovedTexts = append(cur.RemovedTexts, line[1:])
					oldLine++
					oldRemain--
					continue
				case strings.HasPrefix(line, " ") || line == "":
					newLine++
					oldLine++
					oldRemain--
					newRemain--
					continue
				default:
					return nil, fmt.Errorf("diff line %d: unexpected hunk line %q", i+1, truncate(line))
				}
			}
			inHunk = false
		}

		switch {
		case strings.HasPrefix(line, "diff --git "):
			c := startChange()
			if oldPath, newPath, ok := splitDiffGitLine(line); ok {
				c.OldPath = oldPath
				c.Path = newPath
			}
			fromGitHeader = true
			sawStructure = true
		case strings.HasPrefix(line, "new file mode "):
			if cur == nil {
				startChange()
			}
			cur.Status = StatusAdded
			sawStructure = true
		case strings.HasPrefix(line, "deleted file mode "):
			if cur == nil {
				startChange()
			}
			cur.Status = StatusDeleted
			sawStructure = true
		case strings.HasPrefix(line, "rename from "):
			if cur == nil {
				startChange()
			}
			cur.OldPath = unquoteGitPath(strings.TrimPrefix(line, "rename from "))
			if cur.Status != StatusCopied {
				cur.Status = StatusRenamed
			}
			sawStructure = true
		case strings.HasPrefix(line, "rename to "):
			if cur == nil {
				startChange()
			}
			cur.Path = unquoteGitPath(strings.TrimPrefix(line, "rename to "))
			cur.Status = StatusRenamed
			sawStructure = true
		case strings.HasPrefix(line, "copy from "):
			if cur == nil {
				startChange()
			}
			cur.OldPath = unquoteGitPath(strings.TrimPrefix(line, "copy from "))
			cur.Status = StatusCopied
			sawStructure = true
		case strings.HasPrefix(line, "copy to "):
			if cur == nil {
				startChange()
			}
			cur.Path = unquoteGitPath(strings.TrimPrefix(line, "copy to "))
			cur.Status = StatusCopied
			sawStructure = true
		case strings.HasPrefix(line, "--- "):
			p := diffHeaderPath(strings.TrimPrefix(line, "--- "), "a/")
			needsNew := cur == nil || (!fromGitHeader && (len(cur.AddedLines) > 0 || len(cur.RemovedLines) > 0 ||
				(cur.OldPath != "" && cur.Path != "")))
			if needsNew {
				startChange()
			}
			if p == "/dev/null" {
				if cur.Status != StatusRenamed && cur.Status != StatusCopied {
					cur.Status = StatusAdded
				}
				cur.OldPath = ""
			} else {
				cur.OldPath = p
			}
			fromGitHeader = false
			sawStructure = true
		case strings.HasPrefix(line, "+++ "):
			p := diffHeaderPath(strings.TrimPrefix(line, "+++ "), "b/")
			if cur == nil {
				startChange()
			}
			if p == "/dev/null" {
				if cur.Status != StatusAdded {
					cur.Status = StatusDeleted
				}
			} else {
				cur.Path = p
			}
			fromGitHeader = false
			sawStructure = true
		case strings.HasPrefix(line, "@@ "):
			m := hunkHeaderRe.FindStringSubmatch(line)
			if m == nil {
				return nil, fmt.Errorf("diff line %d: malformed hunk header %q", i+1, truncate(line))
			}
			if cur == nil {
				return nil, fmt.Errorf("diff line %d: hunk without file header", i+1)
			}
			var err error
			if oldLine, err = strconv.Atoi(m[1]); err != nil {
				return nil, fmt.Errorf("diff line %d: bad old start: %w", i+1, err)
			}
			if oldRemain, err = hunkCount(m[2]); err != nil {
				return nil, fmt.Errorf("diff line %d: bad old count: %w", i+1, err)
			}
			if newLine, err = strconv.Atoi(m[3]); err != nil {
				return nil, fmt.Errorf("diff line %d: bad new start: %w", i+1, err)
			}
			if newRemain, err = hunkCount(m[4]); err != nil {
				return nil, fmt.Errorf("diff line %d: bad new count: %w", i+1, err)
			}
			inHunk = true
			sawStructure = true
		case strings.HasPrefix(line, "index "),
			strings.HasPrefix(line, "similarity index "),
			strings.HasPrefix(line, "dissimilarity index "),
			strings.HasPrefix(line, "old mode "),
			strings.HasPrefix(line, "new mode "),
			strings.HasPrefix(line, "Binary files "),
			strings.HasPrefix(line, `\`):
			// Metadata and the "No newline at end of file" marker.
		default:
			if strings.TrimSpace(line) != "" && cur == nil && !sawStructure {
				return nil, fmt.Errorf("diff line %d: not a unified diff: %q", i+1, truncate(line))
			}
		}
	}
	if inHunk && (oldRemain > 0 || newRemain > 0) {
		return nil, fmt.Errorf("truncated hunk: %d old and %d new line(s) missing", oldRemain, newRemain)
	}
	if strings.TrimSpace(text) != "" && len(changes) == 0 && !sawStructure {
		return nil, fmt.Errorf("not a unified diff")
	}
	out := make([]FileChange, 0, len(changes))
	for _, c := range changes {
		if c.Path == "" {
			return nil, fmt.Errorf("diff entry %q has no head path", c.OldPath)
		}
		out = append(out, *c)
	}
	return out, nil
}

func hunkCount(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	return strconv.Atoi(raw)
}

func splitDiffGitLine(line string) (oldPath, newPath string, ok bool) {
	fields := strings.Fields(strings.TrimPrefix(line, "diff --git "))
	if len(fields) < 2 {
		return "", "", false
	}
	oldPath = stripKnownPrefix(unquoteGitPath(fields[0]), "a/")
	newPath = stripKnownPrefix(unquoteGitPath(fields[1]), "b/")
	return oldPath, newPath, true
}

func stripKnownPrefix(p, prefix string) string {
	if strings.HasPrefix(p, prefix) {
		return p[len(prefix):]
	}
	return p
}

func unquoteGitPath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	return s
}

func diffHeaderPath(raw, prefix string) string {
	if i := strings.IndexByte(raw, '\t'); i >= 0 {
		raw = raw[:i]
	}
	p := unquoteGitPath(raw)
	if p == "/dev/null" {
		return p
	}
	return stripKnownPrefix(p, prefix)
}

// DiscoverDocs returns every documentation page under root as slash paths
// relative to repoDir, sorted. A relative root is resolved against repoDir; an
// empty repoDir means the process working directory.
func DiscoverDocs(root, repoDir string) ([]string, error) {
	if repoDir == "" {
		repoDir = "."
	}
	repoAbs, err := filepath.Abs(repoDir)
	if err != nil {
		return nil, err
	}
	if root == "" {
		root = DefaultDocsRoot
	}
	rootAbs := filepath.FromSlash(root)
	if !filepath.IsAbs(rootAbs) {
		rootAbs = filepath.Join(repoAbs, rootAbs)
	}
	return discoverAbs(rootAbs, repoAbs)
}

func discoverAbs(rootAbs, repoAbs string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(rootAbs, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		if !isDocPath(p) {
			return nil
		}
		rel, rerr := filepath.Rel(repoAbs, p)
		if rerr != nil {
			return rerr
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func isDocPath(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

func truncate(s string) string {
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}
