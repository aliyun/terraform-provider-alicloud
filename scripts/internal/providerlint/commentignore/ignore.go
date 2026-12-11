// Package commentignore defines an Analyzer that collects lintignore comments
// for use by other analyzers.
package commentignore

import (
	"go/ast"
	"go/token"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const commentIgnorePrefix = "lintignore:"

// Analyzer collects the source ranges suppressed by lintignore comments.
var Analyzer = &analysis.Analyzer{
	Name:       "commentignore",
	Doc:        "collect lintignore comments for other analyzers",
	Run:        run,
	ResultType: reflect.TypeOf(new(Ignorer)),
}

type ignore struct {
	pos token.Pos
	end token.Pos
}

// Ignorer reports whether a diagnostic is suppressed for an analyzer.
type Ignorer struct {
	ignores map[string][]ignore
}

// ShouldIgnore reports whether key is ignored for node.
func (i *Ignorer) ShouldIgnore(key string, node ast.Node) bool {
	for _, ignored := range i.ignores[key] {
		if ignored.pos <= node.Pos() && ignored.end >= node.End() {
			return true
		}
	}
	return false
}

// ignoreText reports the analyzer list of a lintignore directive. Line
// comments and block comments are both accepted so a directive cannot be
// silently dropped because of its comment style.
func ignoreText(comment string) (string, bool) {
	var text string
	switch {
	case strings.HasPrefix(comment, "//"):
		text = strings.TrimLeft(strings.TrimPrefix(comment, "//"), " ")
	case strings.HasPrefix(comment, "/*"):
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(comment, "/*"), "*/"))
	default:
		return "", false
	}
	if !strings.HasPrefix(text, commentIgnorePrefix) {
		return "", false
	}
	return strings.TrimPrefix(text, commentIgnorePrefix), true
}

func run(pass *analysis.Pass) (any, error) {
	ignores := map[string][]ignore{}
	for _, file := range pass.Files {
		for node, commentGroups := range ast.NewCommentMap(pass.Fset, file, file.Comments) {
			for _, commentGroup := range commentGroups {
				for _, comment := range commentGroup.List {
					if comment == nil {
						continue
					}
					commentIgnore, ok := ignoreText(comment.Text)
					if !ok {
						continue
					}
					keys := strings.TrimSpace(strings.Split(commentIgnore, "//")[0])
					for _, key := range strings.Split(keys, ",") {
						key = strings.TrimSpace(key)
						if key == "" {
							continue
						}
						ignores[key] = append(ignores[key], ignore{pos: node.Pos(), end: node.End()})
					}
				}
			}
		}
	}
	return &Ignorer{ignores: ignores}, nil
}
