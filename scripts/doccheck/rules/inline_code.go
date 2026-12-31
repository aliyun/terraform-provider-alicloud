package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

// InlineCode ports scripts/document/inlinecode/inline_code_check.go: attribute
// descriptions must set values, enum members and attribute names in inline
// code. It judges only the added lines of a diff (the whole page in --all
// mode) and skips fenced code blocks, whose quotes are syntax.
type InlineCode struct{}

func (InlineCode) ID() string           { return "doc/inline-code" }
func (InlineCode) UsesAddedLines() bool { return true }

var (
	// defaultAnchor anchors a default-value statement. "Default value is" is
	// deliberately absent: in stock prose it introduces a sentence ("The
	// default value is determined by the API"), not a value.
	inlineDefaultAnchor = regexp.MustCompile(`(?i)\bdefaults?\s+to\b|\bdefault\s+value\s*[:：]|\bdefault\s*[:：]`)
	inlineValidAnchor   = regexp.MustCompile(`(?i)\bvalid\s+values?\s*[:：]`)
	// inlineBullet matches an attribute bullet and captures the description; the
	// attribute name itself is already in inline code.
	inlineBullet = regexp.MustCompile("^\\s*[*-]\\s+`[^`]+`\\s*-\\s*(.*)$")
	// inlineCodeSpan blanks an inline-code span so its content stops matching
	// the prose rules.
	inlineCodeSpan = regexp.MustCompile("`[^`]*`")
	// inlineLinkTarget is the destination half of a Markdown link. An anchor
	// there ("See [`x`](#environment_info)") is machine syntax, not prose.
	inlineLinkTarget = regexp.MustCompile(`\]\([^)]*\)`)
	// inlineTimeoutClause is the per-operation timeout declaration in the
	// Timeouts section - "(Defaults to 5 mins)". It declares a duration, not an
	// attribute value.
	inlineTimeoutClause = regexp.MustCompile(`(?i)\(defaults?\s+to\s+\d+\s*(?:s|m|h|secs?|seconds?|mins?|minutes?|hours?)\b[^)]*\)`)
	// inlineQuotedValue is the single-quote content shape that owes backticks:
	// one token, no spaces. Quoted prose ('see the note') stays out of scope.
	inlineQuotedValue = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.\-]*$`)
	// inlineFirstToken extracts the leading token of a value expression for
	// the message.
	inlineFirstToken = regexp.MustCompile(`^[^\s,;()]+`)
)

// inlineViolation is one style breach: what is wrong and the edit that fixes it.
type inlineViolation struct {
	reason string
	hint   string
}

func (InlineCode) Check(ctx *doccheck.Context) []doccheck.Result {
	doc := ctx.Doc
	if doc == nil {
		return nil
	}
	var results []doccheck.Result
	for _, line := range ctx.AddedLines() {
		if doc.InFence(line) {
			continue
		}
		for _, v := range inlineViolations(doc.Line(line)) {
			results = append(results, doccheck.Result{
				Line:     line,
				Severity: doccheck.SeverityError,
				Message:  v.reason + " (fix: " + v.hint + ")",
			})
		}
	}
	return results
}

// inlineViolations returns one violation per style breach found in one line.
func inlineViolations(line string) []inlineViolation {
	// Machine syntax that merely resembles prose is masked first: link anchors
	// and timeout declarations must not be read as values or attribute names.
	work := maskInlineSpans(line, inlineLinkTarget)
	work = maskInlineSpans(work, inlineTimeoutClause)

	var found []inlineViolation

	// 1. A value after a default/valid-values anchor must be inline code.
	for _, anchor := range []*regexp.Regexp{inlineDefaultAnchor, inlineValidAnchor} {
		for _, loc := range anchor.FindAllStringIndex(work, -1) {
			if v := unhighlightedValue(work, loc[1]); v != nil {
				found = append(found, *v)
			}
		}
	}

	// 2. Values are never quoted with single quotes; English apostrophes are
	// not quotes and are left alone.
	found = append(found, singleQuotedValues(work)...)

	// 3. Attribute names mentioned in a bullet's description must be inline
	// code.
	if match := inlineBullet.FindStringSubmatch(work); match != nil {
		found = append(found, bareAttributeNames(match[1])...)
	}

	// One line can carry the same breach twice (two anchors, one value); the
	// author fixes the line once, so report it once.
	seen := make(map[string]bool, len(found))
	unique := found[:0]
	for _, v := range found {
		if seen[v.reason] {
			continue
		}
		seen[v.reason] = true
		unique = append(unique, v)
	}
	return unique
}

// maskInlineSpans blanks every match of pattern, keeping the line length so
// anchors after a masked span keep their position.
func maskInlineSpans(line string, pattern *regexp.Regexp) string {
	return pattern.ReplaceAllStringFunc(line, func(span string) string {
		return strings.Repeat(" ", len(span))
	})
}

// unhighlightedValue inspects the text after an anchor. An empty tail means
// the value continues on the next line (a nested list of valid values) and is
// not judged here.
func unhighlightedValue(line string, from int) *inlineViolation {
	if from > len(line) {
		return nil
	}
	tail := strings.TrimLeft(line[from:], " \t:：=为")
	if tail == "" || strings.HasPrefix(tail, "`") {
		return nil
	}
	if strings.HasPrefix(tail, "'") || strings.HasPrefix(tail, "\"") ||
		strings.HasPrefix(tail, "“") || strings.HasPrefix(tail, "‘") {
		return &inlineViolation{
			reason: "value must be set in inline code, not quotes",
			hint:   "drop the quotes and wrap the value in backticks",
		}
	}
	token := firstInlineToken(tail)
	return &inlineViolation{
		reason: fmt.Sprintf("value %q must be set in inline code", token),
		hint:   "wrap the value in backticks: `" + token + "`",
	}
}

// firstInlineToken returns the leading token of a value expression.
func firstInlineToken(text string) string {
	if match := inlineFirstToken.FindString(text); match != "" {
		return strings.TrimRight(match, ".,;:")
	}
	return strings.TrimRight(text, ".,;:")
}

// singleQuotedValues reports single-quoted tokens outside inline code. A quote
// directly after a letter or digit is an English apostrophe ("user's").
func singleQuotedValues(line string) []inlineViolation {
	masked := inlineCodeSpan.ReplaceAllStringFunc(line, func(span string) string {
		return strings.Repeat(" ", len(span))
	})

	var found []inlineViolation
	for i := 0; i < len(masked); i++ {
		if masked[i] != '\'' {
			continue
		}
		if i > 0 && isWordByte(masked[i-1]) {
			continue
		}
		end := strings.IndexByte(masked[i+1:], '\'')
		if end < 0 {
			// An unterminated quote is a rendering bug of its own.
			found = append(found, inlineViolation{
				reason: "unterminated single quote",
				hint:   "close the quote, or drop it and wrap the value in backticks",
			})
			return found
		}
		inner := masked[i+1 : i+1+end]
		if inlineQuotedValue.MatchString(inner) {
			found = append(found, inlineViolation{
				reason: fmt.Sprintf("value %q must be set in inline code, not single quotes", inner),
				hint:   "replace the quotes with backticks: `" + inner + "`",
			})
		}
		i += end + 1
	}
	return found
}

// isWordByte reports whether b continues a word, i.e. an apostrophe position.
func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// bareAttributeNames reports snake_case identifiers in a description that are
// not inline code. Single-word prose ("port", "status") is not a name in this
// corpus and is left alone; the naming shape is the underscore.
func bareAttributeNames(description string) []inlineViolation {
	masked := inlineCodeSpan.ReplaceAllStringFunc(description, func(span string) string {
		return strings.Repeat(" ", len(span))
	})

	var found []inlineViolation
	for _, token := range strings.FieldsFunc(masked, func(r rune) bool {
		return !(r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z')
	}) {
		if !strings.Contains(token, "_") || token[0] < 'a' || token[0] > 'z' {
			continue
		}
		found = append(found, inlineViolation{
			reason: fmt.Sprintf("attribute name %q must be set in inline code", token),
			hint:   "wrap the name in backticks: `" + token + "`",
		})
	}
	return found
}
