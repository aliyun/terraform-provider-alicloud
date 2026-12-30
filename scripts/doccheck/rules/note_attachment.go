package rules

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

// NoteAttachment ports the custom markdownlint rule ALICLOUD100: an
// attribute-level NOTE/WARNING callout needs a blank line before it and must
// align with the attribute list it follows.
type NoteAttachment struct{}

func (NoteAttachment) ID() string           { return "doc/note-attachment" }
func (NoteAttachment) UsesAddedLines() bool { return false }

var (
	noteAttachmentRe = regexp.MustCompile(`(?i)^ *(->|~>)\s*\*\*(NOTE|WARNING)\b`)
	noteListRe       = regexp.MustCompile(`^(\s*)(?:[*+] |\d+\. |- )`)
	noteFenceRe      = regexp.MustCompile("^\\s{0,3}(```+|~~~+)")
	noteHeadingRe    = regexp.MustCompile(`^#{1,6} `)
	noteAttrBulletRe = regexp.MustCompile("^\\s*[*+-] `[^`]+`\\s*-")
)

func (NoteAttachment) Check(ctx *doccheck.Context) []doccheck.Result {
	doc := ctx.Doc
	if doc == nil {
		return nil
	}
	lines := doc.Lines()
	fenced := make([]bool, len(lines))
	inFence := false
	for f, line := range lines {
		if noteFenceRe.MatchString(line) {
			inFence = !inFence
		} else {
			fenced[f] = inFence
		}
	}
	indentOf := func(line string) int {
		return len(line) - len(strings.TrimLeft(line, " "))
	}
	isBlank := func(line string) bool {
		return strings.TrimSpace(line) == ""
	}
	var results []doccheck.Result
	for i, line := range lines {
		if !noteAttachmentRe.MatchString(line) || fenced[i] {
			continue
		}
		indent := indentOf(line)
		blankBefore := i == 0 || isBlank(lines[i-1])

		j := i - 1
		for j >= 0 && isBlank(lines[j]) {
			j--
		}
		shallowest := -1
		nearestAttr := -1
		k := j
		for k >= 0 {
			current := lines[k]
			if noteFenceRe.MatchString(current) || noteHeadingRe.MatchString(current) || fenced[k] {
				break
			}
			if m := noteListRe.FindStringSubmatch(current); m != nil {
				bulletIndent := len(m[1])
				if shallowest == -1 || bulletIndent < shallowest {
					shallowest = bulletIndent
				}
				if nearestAttr == -1 && noteAttrBulletRe.MatchString(current) {
					nearestAttr = bulletIndent
				}
				k--
				for k >= 0 && isBlank(lines[k]) {
					k--
				}
				continue
			}
			if indentOf(current) > 0 {
				k--
				for k >= 0 && isBlank(lines[k]) {
					k--
				}
				continue
			}
			break
		}
		if nearestAttr == -1 {
			continue
		}

		c := i + 1
		for c < len(lines) && isBlank(lines[c]) {
			c++
		}
		nextBullet := -1
		if c < len(lines) {
			if m := noteListRe.FindStringSubmatch(lines[c]); m != nil {
				nextBullet = len(m[1])
			}
		}
		interrupting := nextBullet != -1 && nextBullet >= nearestAttr
		var legal []int
		if interrupting {
			legal = []int{nearestAttr + 2}
		} else {
			legal = appendUniqueInt(legal, shallowest+2)
			legal = appendUniqueInt(legal, nearestAttr+2)
		}
		wrongIndent := true
		for _, want := range legal {
			if indent == want {
				wrongIndent = false
				break
			}
		}
		if !blankBefore || wrongIndent {
			legalText := make([]string, len(legal))
			for idx, want := range legal {
				legalText[idx] = strconv.Itoa(want)
			}
			target := strings.Join(legalText, " or ")
			var problems []string
			if !blankBefore {
				problems = append(problems, "must be preceded by a blank line")
			}
			if wrongIndent {
				problems = append(problems, fmt.Sprintf("must be indented to %s spaces (found %d)", target, indent))
			}
			results = append(results, doccheck.Result{
				Line:     i + 1,
				Severity: doccheck.SeverityError,
				Message:  "NOTE/WARNING callout " + strings.Join(problems, " and "),
			})
		}
	}
	return results
}

func appendUniqueInt(values []int, v int) []int {
	for _, existing := range values {
		if existing == v {
			return values
		}
	}
	return append(values, v)
}
