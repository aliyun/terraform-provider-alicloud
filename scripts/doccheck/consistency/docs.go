package consistency

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// DocsAttribute is one attribute bullet parsed from a docs page. Line is the
// 1-based line of the bullet so comparison findings point at the page text;
// Description is the bullet tail the semantic comparison reads documented
// defaults and value domains out of.
type DocsAttribute struct {
	Name        string
	Line        int
	Optional    bool
	Required    bool
	ForceNew    bool
	Deprecated  string
	Description string
}

var (
	argsHeadingRe  = regexp.MustCompile("## Argument Reference")
	attrsHeadingRe = regexp.MustCompile("## Attributes Reference")
	// secondLevelRe keeps dots in the heading so a schema-backed dotted path
	// gets a format diagnostic instead of silently losing its nested scope.
	secondLevelRe = regexp.MustCompile("^### `([a-zA-Z_\\.0-9-]*)`")
	// argumentFieldRe matches an Argument Reference bullet and captures its
	// name, the first closed parenthesized modifier group and the description.
	argumentFieldRe = regexp.MustCompile("^\\* `([^`]*)`[ ]*-? ?(\\(.*\\)) ?(.*)")
	// attributeFieldRe captures the name and the whole description tail of an
	// Attributes Reference bullet. The name class is deliberately wider than
	// the attribute-name contract so a see-also/grouping bullet is captured
	// here and rejected by parseMatchLine instead of falling through.
	attributeFieldRe = regexp.MustCompile("^\\s*[*+-] `([^`]*)`[ ]*-?(.*)")
	// nestedAttributeFieldRe requires the '-' delimiter on nested bullets so
	// value bullets like `- \`true\`: ...` are not mistaken for attributes;
	// the legacy `+` marker is accepted too.
	nestedAttributeFieldRe = regexp.MustCompile("^\\s+[*+-] `[^`]*`[ ]*-")
	docNameRe              = regexp.MustCompile("[a-z0-9A-Z_]*")
	// attributeNameRe is the attribute-name contract shared by both reference
	// sections: a bullet whose backticked text carries anything else — a space,
	// a slash, a dot — is a documentation grouping/see-also line, not an
	// attribute entry.
	attributeNameRe = regexp.MustCompile(`^[a-zA-Z_0-9]+$`)
	// Attribute-phase modifiers are matched only inside a CLOSED parenthesized
	// group whose members all belong to the documentation vocabulary; one prose
	// member voids the whole group.
	attrModifierGroupRe  = regexp.MustCompile(`\([^()]*\)`)
	attrModifierMemberRe = regexp.MustCompile(`^(?:Optional|Required|ForceNew|Deprecated|Computed|Sensitive|List|List of String|Set|Map|MapString|JsonString|String|Int|Float|Bool|Number|Object)$`)
	attrVersionMemberRe  = regexp.MustCompile(`^(?:Available|Deprecated)(?:\s+(?:since|in|from))?\s+(?:v?\d[\w.+]*|待发布)\.?$`)
	// argumentModifierGroupRe parses only the first closed parenthesized group
	// of an Argument bullet; modifiers may carry version or condition suffixes,
	// and both comma variants are used in the docs.
	argumentModifierGroupRe = regexp.MustCompile(`^\(([^)]*)\)`)
	argumentModifierRe      = regexp.MustCompile(`^(?:\*\*)?(Optional|Required|ForceNew)(?:\*\*)?(?:\s|$)`)
)

// parseResourceDocs reads one docs page into attributes keyed by the schema
// path. It returns the attributes documented in both reference sections so the
// caller can classify them against the schema: input-only repeats are warnings,
// not failures, because long-standing pages list an input again as an output.
//
// A nil schemaKeys set means the schema is unknown (the parser is unit tested
// in isolation), where the historical assumption that every `### `block“
// heading is an attribute is kept.
func parseResourceDocs(resourceName, docsPath string, isResource bool, schemaKeys map[string]struct{}) (map[string]DocsAttribute, []string, error) {
	splitRes := strings.Split(resourceName, "alicloud_")
	if len(splitRes) < 2 {
		return nil, nil, fmt.Errorf("parsing resource name %s failed", resourceName)
	}

	filePath := strings.Join([]string{docsPath, splitRes[1], ".html.markdown"}, "")

	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	attributes := make(map[string]DocsAttribute)

	name := filepath.Base(filePath)
	resourceName = "alicloud_" + docNameRe.FindString(name)

	scanner := bufio.NewScanner(file)
	phase := "Argument"
	record := false
	subAttributeName := ""
	line := 0
	rootPrefixLen := 0
	rootName := ""
	// indentStep is the per-list indentation increment detected from the
	// first descent in the Attribute phase: markdownlint (MD007) mandates two
	// spaces while legacy docs use four, so both must be parsed.
	indentStep := 0
	extraResourceAttribute := map[string]struct{}{}
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if strings.HasPrefix(text, "#") && (strings.HasSuffix(text, "Timeouts") || strings.HasSuffix(text, "Import")) {
			break
		}
		if argsHeadingRe.MatchString(text) {
			record = true
			phase = "Argument"
			continue
		}
		if attrsHeadingRe.MatchString(text) {
			record = true
			phase = "Attribute"
			subAttributeName = ""
			continue
		}
		if secondLevelRe.MatchString(strings.TrimSpace(text)) {
			record = true
			parts := strings.Split(strings.TrimSpace(text), " ")
			heading := strings.Trim(parts[len(parts)-1], "`")
			block := strings.Replace(heading, "-", ".", -1)
			ownsScope := headingOwnsScope(block, schemaKeys)
			if strings.Contains(heading, ".") && ownsScope {
				return nil, nil, fmt.Errorf("nested block heading %q at %s:%d must use '-' instead of '.' as the schema path separator; use %q", heading, filePath, line, strings.ReplaceAll(heading, ".", "-"))
			}
			// Only a heading that names a schema attribute opens a nested
			// path scope; a block heading absent from the schema is a
			// documentation grouping and must not prefix the bullets below.
			if ownsScope {
				subAttributeName = block
			} else {
				subAttributeName = ""
			}
			// A `### `block`` heading opens a fresh attribute scope: the
			// indentation context of the previous list must not bleed in.
			rootPrefixLen = 0
			rootName = ""
			indentStep = 0
			continue
		}
		if !record {
			continue
		}
		var matched [][]string
		if phase == "Argument" {
			matched = argumentFieldRe.FindAllStringSubmatch(text, 1)
		} else if phase == "Attribute" {
			matched = attributeFieldRe.FindAllStringSubmatch(text, 1)
		}

		for _, m := range matched {
			if phase == "Attribute" {
				if strings.TrimLeft(text, " \t") != text && !nestedAttributeFieldRe.MatchString(text) {
					continue
				}
				thisLen := len(text) - len(strings.TrimLeft(text, " \t"))

				if rootPrefixLen < thisLen {
					// Descending one indentation level: the step is
					// established by the first descent and every subsequent
					// descent must reuse it.
					diff := thisLen - rootPrefixLen
					if indentStep == 0 {
						// A child list starts two to five columns after its
						// parent: one column is still a sibling, six or more
						// is paragraph/code content, not a nested list.
						if diff < 2 || diff > 5 {
							return nil, nil, fmt.Errorf("resource %s docs %s: indentation delta %d is not a nested attribute list", resourceName, docsPath, diff)
						}
						indentStep = diff
					} else if diff != indentStep {
						return nil, nil, fmt.Errorf("resource %s docs %s have not been formatted: inconsistent indentation step", resourceName, docsPath)
					}
					if subAttributeName != "" {
						subAttributeName += "." + rootName
					} else {
						subAttributeName = rootName
					}
					rootName = m[1]
				} else if rootPrefixLen > thisLen {
					parts := strings.Split(subAttributeName, ".")
					backIndex := rootPrefixLen - thisLen
					// Ascending back toward a sibling or ancestor: the delta
					// must be a whole multiple of the detected step.
					if indentStep == 0 || backIndex%indentStep != 0 {
						return nil, nil, fmt.Errorf("resource %s docs %s have not been formatted: indent step %d does not divide indent delta %d", resourceName, docsPath, indentStep, backIndex)
					}
					backIndex /= indentStep
					if len(parts) > 0 {
						for backIndex > 0 {
							backIndex--
							if strings.Contains(subAttributeName, ".") {
								subAttributeName = strings.TrimSuffix(strings.TrimSuffix(subAttributeName, parts[len(parts)-1]), ".")
								parts = parts[:len(parts)-1]
							} else {
								subAttributeName = ""
							}
							rootName = m[1]
						}
					}
				} else {
					rootName = m[1]
				}
				rootPrefixLen = thisLen
			}
			attribute := parseMatchLine(m, phase, subAttributeName)
			if attribute == nil {
				continue
			}
			attribute.Line = line
			// A repeat is only the Argument/Attributes conflict this check
			// exists for when it happens in the Attributes Reference; a field
			// legitimately listed once per grouping section inside the
			// Argument Reference is not an output repeated as an argument.
			if _, ok := attributes[attribute.Name]; !ok {
				attributes[attribute.Name] = *attribute
			} else if isResource && phase == "Attribute" {
				extraResourceAttribute[attribute.Name] = struct{}{}
			}
			if phase == "Attribute" {
				for key := range extraResourceAttribute {
					if strings.HasPrefix(attribute.Name, key+".") {
						delete(extraResourceAttribute, key)
					}
				}
			}
		}
	}

	duplicates := make([]string, 0, len(extraResourceAttribute))
	for key := range extraResourceAttribute {
		duplicates = append(duplicates, key)
	}
	sort.Strings(duplicates)

	return attributes, duplicates, nil
}

// headingOwnsScope reports whether a `### `name“ heading names a schema
// attribute (or an attribute path prefix) and therefore prefixes the bullets
// below it. Documentation-only grouping headings must leave the prefix empty.
func headingOwnsScope(name string, schemaKeys map[string]struct{}) bool {
	if schemaKeys == nil {
		return true
	}
	if name == "" {
		return false
	}
	if _, ok := schemaKeys[name]; ok {
		return true
	}
	prefix := name + "."
	for key := range schemaKeys {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// attrModifierGroups returns the closed parenthesized groups of an Attribute
// phase description tail whose comma-separated members all belong to the
// documentation vocabulary. A group is taken whole or dropped whole.
func attrModifierGroups(text string) []string {
	groups := attrModifierGroupRe.FindAllString(text, -1)
	matched := make([]string, 0, len(groups))
	for _, group := range groups {
		members := strings.Split(strings.TrimSuffix(strings.TrimPrefix(group, "("), ")"), ",")
		vocabulary := true
		for _, member := range members {
			member = strings.TrimSpace(member)
			if !attrModifierMemberRe.MatchString(member) && !attrVersionMemberRe.MatchString(member) {
				vocabulary = false
				break
			}
		}
		if vocabulary {
			matched = append(matched, group)
		}
	}
	return matched
}

// argumentDescription reconstructs the Argument bullet description. The
// legacy argumentFieldRe group 2 is greedy up to the last parenthesis of the
// line, so the tail after the first modifier group is recovered from group 2
// plus group 3 instead of trusting group 3 alone.
func argumentDescription(group2, group3 string) string {
	rest := group2
	if loc := argumentModifierGroupRe.FindStringIndex(rest); loc != nil {
		rest = rest[loc[1]:]
	}
	rest = strings.TrimSpace(rest)
	group3 = strings.TrimSpace(group3)
	switch {
	case rest == "":
		return group3
	case group3 == "":
		return rest
	default:
		return rest + " " + group3
	}
}

// parseMatchLine turns one bullet regex match into a DocsAttribute. A
// backticked bullet that does not name an attribute — "HTTP Listener",
// "foo.bar", a path — is a documentation grouping or see-also line and stays
// out of the docs map in both comparison directions.
func parseMatchLine(words []string, phase, rootName string) *DocsAttribute {
	if len(words) < 2 || !attributeNameRe.MatchString(words[1]) {
		return nil
	}
	result := DocsAttribute{}
	name := words[1]
	if rootName != "" {
		name = rootName + "." + words[1]
	}
	switch phase {
	case "Argument":
		if len(words) < 4 {
			return nil
		}
		result.Name = name
		result.Description = argumentDescription(words[2], words[3])
		if group := argumentModifierGroupRe.FindStringSubmatch(words[2]); len(group) == 2 {
			modifiers := strings.ReplaceAll(group[1], "，", ",")
			for _, modifier := range strings.Split(modifiers, ",") {
				match := argumentModifierRe.FindStringSubmatch(strings.TrimSpace(modifier))
				if len(match) != 2 {
					continue
				}
				switch match[1] {
				case "Optional":
					result.Optional = true
				case "Required":
					result.Required = true
				case "ForceNew":
					result.ForceNew = true
				}
			}
		}
		if strings.Contains(words[2], "Deprecated") {
			result.Deprecated = "Deprecated since"
		}
		return &result
	case "Attribute":
		if len(words) < 3 {
			return nil
		}
		result.Name = name
		result.Description = strings.TrimSpace(words[2])
		// Attribute-phase docs embed the modifier inside a closed parenthesized
		// group (e.g. "- (Optional) The tag ..."): a plain Contains would
		// mistake free-form prose for a modifier. Deprecated keeps its legacy
		// Contains behavior.
		for _, group := range attrModifierGroups(words[2]) {
			if strings.Contains(group, "Optional") {
				result.Optional = true
			}
			if strings.Contains(group, "Required") {
				result.Required = true
			}
			if strings.Contains(group, "ForceNew") {
				result.ForceNew = true
			}
		}
		if strings.Contains(words[2], "Deprecated") {
			result.Deprecated = "Deprecated since"
		}
		return &result
	}
	return nil
}
