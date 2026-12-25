package main

// Inline-code highlighting gate for the generated documentation.
//
// house style (provider-resource-review R8.6 and the docs skill) requires every
// value, enum member and attribute name in an attribute description to be set
// in inline code: "Defaults to `x`", "Valid values: `a`, `b`". The rest of the
// gate stack does not see these: markdownlint only parses block structure,
// document_check reconciles page registration, and the consistency checker
// compares the modifier column. Stock pages therefore carry thousands of
// unhighlighted values, so this checker judges the ADDED LINES of a unified
// diff only - the increment, never the history. Running it over added lines is
// what makes the gate enforceable today; a whole-file variant would fail on
// every page it touches.
//
// Sample code is out of scope. A fenced block quotes values because its
// language requires quotes, and rewriting them to backticks would break the
// example: the checker therefore tracks fence state and judges prose only.

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const docsPrefix = "website/docs/"

var (
	// defaultAnchor anchors a default-value statement. "Default value is" is
	// deliberately absent: in stock prose it introduces a sentence ("The
	// default value is determined by the API"), not a value, and a sentence
	// check cannot be made reliable without rewriting the line anyway.
	defaultAnchor = regexp.MustCompile(`(?i)\bdefaults?\s+to\b|\bdefault\s+value\s*[:：]|\bdefault\s*[:：]`)
	validAnchor   = regexp.MustCompile(`(?i)\bvalid\s+values?\s*[:：]`)
	// bullet matches an attribute bullet and captures the description; the
	// attribute name itself is already in inline code and is not part of the
	// description.
	bullet = regexp.MustCompile("^\\s*[*-]\\s+`[^`]+`\\s*-\\s*(.*)$")
	// inlineCode blanks an inline-code span so its content stops matching the
	// prose rules.
	inlineCode = regexp.MustCompile("`[^`]*`")
	// linkTarget is the destination half of a Markdown link. An anchor there
	// ("See [`x`](#environment_info)") is machine syntax, not prose, and the
	// underscore in it never owes inline code.
	linkTarget = regexp.MustCompile(`\]\([^)]*\)`)
	// timeoutClause is the per-operation timeout declaration in the Timeouts
	// section - "(Defaults to 5 mins)". It shares the word "Defaults to" with a
	// real default but declares a duration, not an attribute value. Trailing
	// annotations inside the parentheses (", Available since v2.8.0") and
	// shorthand units ("5m.") stay part of the declaration.
	timeoutClause = regexp.MustCompile(`(?i)\(defaults?\s+to\s+\d+\s*(?:s|m|h|secs?|seconds?|mins?|minutes?|hours?)\b[^)]*\)`)
	// quotedValue is the single-quote content shape that owes backticks: one
	// token, no spaces. Quoted prose ('see the note') stays out of scope.
	quotedValue = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.\-]*$`)
	// fenceOpen matches a fenced code block delimiter. Attribute style governs
	// prose; sample code carries quotes by necessity and is never rewritten.
	fenceOpen = regexp.MustCompile("^\\s*(```|~~~)")
)

// violation is one style breach: what is wrong and the edit that fixes it. The
// gate is the last line of defence, so every finding carries its own fix
// instead of sending the author back to the specification.
type violation struct {
	reason string
	hint   string
}

// finding is one added line that violates the inline-code style.
type finding struct {
	file   string
	line   int
	reason string
	hint   string
	text   string
}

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

	file, err := os.Open(*diffPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open diff: %v\n", err)
		os.Exit(2)
	}
	defer file.Close()

	findings, err := checkDiff(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse diff: %v\n", err)
		os.Exit(2)
	}

	for _, f := range findings {
		fmt.Printf("%s:%d: %s\n    %s\n    fix: %s\n", f.file, f.line, f.reason, f.text, f.hint)
	}
	if len(findings) > 0 {
		fmt.Printf("Inline-code check failed: %d finding(s) on added lines.\n\n%s\n", len(findings), houseStyle)
		os.Exit(1)
	}
	fmt.Println("Inline-code check passed: no unhighlighted values on added lines.")
}

// checkDiff walks a unified diff and judges only the lines the patch adds,
// skipping fenced code blocks.
func checkDiff(reader io.Reader) ([]finding, error) {
	var (
		findings []finding
		file     string
		newLine  int
		inHunk   bool
		inFence  bool
	)

	scanner := bufio.NewScanner(reader)
	// Documentation lines can exceed the default 64 KiB buffer only through a
	// broken page; raising it keeps a real finding from being dropped as a
	// scan error.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		raw := scanner.Text()

		switch {
		case strings.HasPrefix(raw, "+++ "):
			file = diffTarget(raw)
			inHunk = false
			inFence = false
			continue
		case strings.HasPrefix(raw, "@@ "):
			start, ok := hunkStart(raw)
			if !ok {
				return nil, fmt.Errorf("unparsable hunk header %q", raw)
			}
			newLine = start
			inHunk = true
			continue
		case !inHunk:
			// File headers, index lines and diff metadata before the first hunk.
			continue
		case strings.HasPrefix(raw, "\\"):
			// "\ No newline at end of file" annotates the previous line.
			continue
		}

		// Every remaining line is prefixed by its diff marker; fence state is
		// tracked on the content so added, context and deleted lines agree.
		content := raw
		if len(raw) > 0 && (raw[0] == '+' || raw[0] == '-' || raw[0] == ' ') {
			content = raw[1:]
		}
		if fenceOpen.MatchString(content) {
			inFence = !inFence
		}

		switch {
		case strings.HasPrefix(raw, "+"):
			if eligible(file) && !inFence {
				for _, v := range violations(content) {
					findings = append(findings, finding{file: file, line: newLine, reason: v.reason, hint: v.hint, text: content})
				}
			}
			newLine++
		case strings.HasPrefix(raw, "-"):
			// Deleted lines do not exist in the new file.
		default:
			// Context line (leading space) or an empty line inside the hunk.
			newLine++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return findings, nil
}

// diffTarget returns the path of a "+++ b/path" header.
func diffTarget(header string) string {
	target := strings.TrimSpace(strings.TrimPrefix(header, "+++ "))
	if target == "/dev/null" {
		return ""
	}
	return strings.TrimPrefix(target, "b/")
}

// hunkStart returns the first line number of the new side of a hunk header.
func hunkStart(header string) (int, bool) {
	plus := strings.Index(header, " +")
	if plus < 0 {
		return 0, false
	}
	rest := header[plus+2:]
	if end := strings.IndexAny(rest, " ,"); end >= 0 {
		rest = rest[:end]
	}
	// "+c,d" / "+c" - the first number is the line of the first added or
	// context line on the new side.
	if comma := strings.Index(rest, ","); comma >= 0 {
		rest = rest[:comma]
	}
	value, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return value, true
}

// eligible reports whether a path is a generated documentation page. Files
// outside website/docs/ never owe the attribute style, and non-Markdown files
// carry no prose at all.
func eligible(path string) bool {
	return path != "" && strings.HasPrefix(path, docsPrefix) &&
		(strings.HasSuffix(path, ".markdown") || strings.HasSuffix(path, ".md"))
}

// violations returns one violation per style breach found in one added line.
func violations(line string) []violation {
	// Machine syntax that merely resembles prose is masked first: link anchors
	// and timeout declarations must not be read as values or attribute names.
	work := maskSpans(line, linkTarget)
	work = maskSpans(work, timeoutClause)

	var found []violation

	// 1. A value after a default/valid-values anchor must be inline code.
	for _, anchor := range []*regexp.Regexp{defaultAnchor, validAnchor} {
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
	// code - the whole point of the style is that a reader can tell a name
	// from prose.
	if match := bullet.FindStringSubmatch(work); match != nil {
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

// maskSpans blanks every match of pattern, keeping the line length so anchors
// after a masked span keep their position.
func maskSpans(line string, pattern *regexp.Regexp) string {
	return pattern.ReplaceAllStringFunc(line, func(span string) string {
		return strings.Repeat(" ", len(span))
	})
}

// unhighlightedValue inspects the text after an anchor. An empty tail means
// the value continues on the next line (a nested list of valid values) and is
// not judged here.
func unhighlightedValue(line string, from int) *violation {
	if from > len(line) {
		return nil
	}
	tail := strings.TrimLeft(line[from:], " \t:：=为")
	if tail == "" || strings.HasPrefix(tail, "`") {
		return nil
	}
	if strings.HasPrefix(tail, "'") || strings.HasPrefix(tail, "\"") ||
		strings.HasPrefix(tail, "“") || strings.HasPrefix(tail, "‘") {
		return &violation{
			reason: "value must be set in inline code, not quotes",
			hint:   "drop the quotes and wrap the value in backticks",
		}
	}
	token := firstToken(tail)
	return &violation{
		reason: fmt.Sprintf("value %q must be set in inline code", token),
		hint:   "wrap the value in backticks: `" + token + "`",
	}
}

// firstToken returns the leading token of a value expression, for the message
// only.
func firstToken(text string) string {
	if match := regexp.MustCompile(`^[^\s,;()]+`).FindString(text); match != "" {
		return strings.TrimRight(match, ".,;:")
	}
	return strings.TrimRight(text, ".,;:")
}

// singleQuotedValues reports single-quoted tokens outside inline code. A quote
// directly after a letter or digit is an English apostrophe ("user's").
func singleQuotedValues(line string) []violation {
	masked := inlineCode.ReplaceAllStringFunc(line, func(span string) string {
		return strings.Repeat(" ", len(span))
	})

	var found []violation
	for i := 0; i < len(masked); i++ {
		if masked[i] != '\'' {
			continue
		}
		if i > 0 && isWordByte(masked[i-1]) {
			continue
		}
		end := strings.IndexByte(masked[i+1:], '\'')
		if end < 0 {
			// An unterminated quote is a rendering bug of its own: the rest of
			// the line renders as literal text, so it must be fixed either way.
			found = append(found, violation{
				reason: "unterminated single quote",
				hint:   "close the quote, or drop it and wrap the value in backticks",
			})
			return found
		}
		inner := masked[i+1 : i+1+end]
		if quotedValue.MatchString(inner) {
			found = append(found, violation{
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
func bareAttributeNames(description string) []violation {
	masked := inlineCode.ReplaceAllStringFunc(description, func(span string) string {
		return strings.Repeat(" ", len(span))
	})

	var found []violation
	for _, token := range strings.FieldsFunc(masked, func(r rune) bool {
		return !(r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z')
	}) {
		if !strings.Contains(token, "_") || token[0] < 'a' || token[0] > 'z' {
			continue
		}
		found = append(found, violation{
			reason: fmt.Sprintf("attribute name %q must be set in inline code", token),
			hint:   "wrap the name in backticks: `" + token + "`",
		})
	}
	return found
}
