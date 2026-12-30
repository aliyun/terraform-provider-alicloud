package rules

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

// Content is the equivalent of the legacy scripts/document/document_check.go
// page checks: frontmatter, title, section headings, examples, argument
// formatting, block headings and links, timeouts, imports, version notes and
// service registration reconciliation.
type Content struct{}

// providerIndexPage is the one documentation page that does not document a
// Terraform object and is exempt from the page template.
const providerIndexPage = "website/docs/index.html.markdown"

func (Content) ID() string           { return "doc/content" }
func (Content) UsesAddedLines() bool { return false }
func (Content) Check(ctx *doccheck.Context) []doccheck.Result {
	doc := ctx.Doc
	if doc == nil {
		return nil
	}
	// The provider index page documents provider configuration, not a
	// Terraform type; its business title and configuration examples do not
	// follow the generated page template. The legacy CI excluded it explicitly.
	if doc.Path == providerIndexPage {
		return nil
	}
	lines := doc.Lines()
	category, pageName := classifyPage(doc.Path)
	resourceName := "alicloud_" + pageName
	expectedTitle := "# " + resourceName
	pageTitleExpected := "page_title: \"Alicloud: " + resourceName + "\""
	kind := kindUnknown
	switch category {
	case pageCategoryEphemeral:
		expectedTitle = "# Ephemeral: " + resourceName
		kind = kindEphemeral
	case pageCategoryFunction:
		expectedTitle = "# Function: " + pageName
		pageTitleExpected = "page_title: \"Alibaba Cloud: " + pageName + "\""
	case pageCategoryGuide:
		expectedTitle = ""
		pageTitleExpected = ""
	default:
		parts := strings.Split(doc.Path, "/")
		switch parts[len(parts)-2] {
		case "r":
			kind = kindResource
		case "d":
			kind = kindDataSource
		case "list-resources":
			kind = kindList
		case "actions":
			kind = kindAction
		}
	}

	pi := providerIndexFor(ctx.RepoDir)
	var results []doccheck.Result
	errAt := func(line int, format string, args ...any) {
		results = append(results, doccheck.Result{
			Line:     line,
			Severity: doccheck.SeverityError,
			Message:  fmt.Sprintf(format, args...),
		})
	}
	warnAt := func(line int, format string, args ...any) {
		results = append(results, doccheck.Result{
			Line:     line,
			Severity: doccheck.SeverityWarning,
			Message:  fmt.Sprintf(format, args...),
		})
	}
	docsContent := strings.Join(lines, "\n")

	titleCheck := false
	titleDescriptionCheck := false
	descriptionCheck := false
	versionChecked := false
	deprecatedNoteSeen := false
	exampleCheck := false
	exampleBlockOpen := false
	argumentCheck := false
	attributesCheck := false
	importCheck := false
	importBlockOpen := false
	timeoutCheck := false
	subcategorySeen := false
	subcategoryValue := ""

scan:
	for idx, text := range lines {
		line := idx + 1
		if line == 1 {
			titleCheck = true
			if text != "---" {
				errAt(line, "Expected: %s. Got: %s.", "---", text)
			}
			continue
		}
		if titleCheck {
			if strings.HasPrefix(text, "layout:") && text != "layout: \"alicloud\"" {
				errAt(line, "Expected: %s. Got: %s.", "layout: \"alicloud\"", text)
				continue
			}
			if strings.HasPrefix(text, "sidebar_current:") {
				errAt(line, "Expected: no sidebar_current field (the Registry reads subcategory only). Got: %s.", text)
				continue
			}
			if strings.HasPrefix(text, "page_title:") {
				if pageTitleExpected != "" {
					if text != pageTitleExpected {
						errAt(line, "Expected: %s. Got: %s.", pageTitleExpected, text)
					}
				} else {
					value := strings.TrimSpace(strings.TrimPrefix(text, "page_title:"))
					if len(value) < 3 || !strings.HasPrefix(value, "\"") || !strings.HasSuffix(value, "\"") ||
						strings.TrimSpace(value[1:len(value)-1]) == "" {
						errAt(line, "Expected: %s. Got: %s.", "page_title: \"<non-empty guide title>\"", text)
					}
				}
				continue
			}
			if strings.HasPrefix(text, "subcategory:") {
				subcategorySeen = true
				subcategoryValue = strings.Trim(strings.TrimSpace(strings.TrimPrefix(text, "subcategory:")), "\"")
				continue
			}
			if strings.HasPrefix(text, "description:") {
				titleDescriptionCheck = true
				if text != "description: |-" {
					errAt(line, "Expected: %s. Got: %s.", "description: |- ", text)
				}
				continue
			}
			if titleDescriptionCheck {
				titleDescriptionCheck = false
				if !strings.HasPrefix(text, "  ") {
					errAt(line, "Expected: %s. Got: %s.", "  "+text, text)
				}
				continue
			}
			if text == "---" {
				titleCheck = false
				descriptionCheck = true
				if msg := subcategoryMessage(pi, resourceName, kind, subcategorySeen, subcategoryValue); msg != "" {
					errAt(0, "%s", msg)
				}
				continue
			}
		}
		if descriptionCheck {
			isBodyTitle := strings.HasPrefix(text, "# alicloud") || strings.HasSuffix(text, resourceName)
			switch category {
			case pageCategoryFunction:
				isBodyTitle = strings.HasPrefix(text, "# Function:")
			case pageCategoryGuide:
				isBodyTitle = false
			}
			if isBodyTitle {
				if titleCheck {
					errAt(line, "docs title has not been closed.")
				}
				if strings.Contains(text, "\\") {
					warnAt(line, "please remove the \\")
					text = strings.Replace(text, "\\", "", -1)
				}
				if text != expectedTitle {
					errAt(line, "Expected: %s. Got: %s.", expectedTitle, text)
				}
				continue
			}
			if strings.Contains(text, "https://help.aliyun.com/") {
				errAt(line, "Expected: an international site link: %s. Got: %s.", "https://www.alibabacloud.com/help", "https://help.aliyun.com/")
				continue
			}
			if strings.Contains(text, "Available since v") {
				versionChecked = true
				const v = "Available since v"
				if strings.Contains(text, v) && !strings.HasPrefix(text, "-> **NOTE:** "+v) {
					parts := strings.Split(text, v)
					errAt(line, "Expected: %s Got: %s", "-> **NOTE:** "+v+strings.Replace(parts[1], "+", "", -1), text)
				}
				continue
			}
			if strings.Contains(text, "Available in v") {
				versionChecked = true
				if strings.Contains(text, "Available in v") {
					parts := strings.Split(text, "Available in v")
					v := "Available since v"
					errAt(line, "Expected: %s Got: %s", parts[0]+v+strings.Replace(parts[1], "+", "", -1), text)
				}
				continue
			}
			if strings.Contains(text, "-> **DEPRECATED:**") || strings.Contains(text, "-> **NOTE:** deprecated since") ||
				strings.Contains(text, "-> **NOTE:** Deprecated since") ||
				(strings.Contains(text, "This resource has been") && (strings.Contains(text, "deprecated") || strings.Contains(text, "DEPRECATED"))) {
				versionChecked = true
				deprecatedNoteSeen = true
				if !strings.HasPrefix(text, "-> **DEPRECATED:**") {
					errAt(line, "Expected: %s. Got: %s.", "-> **DEPRECATED:** This [resource|data source] has been deprecated from vxxx", text)
				}
				continue
			}

			if strings.HasPrefix(text, "## Example Usage") || strings.HasSuffix(text, "Example Usage") {
				descriptionCheck = false
				exampleCheck = true
				if !versionChecked {
					errAt(line, "missing available or deprecated verison info.")
				}
				if text != "## Example Usage" {
					errAt(line, "Expected: %s. Got: %s.", "## Example Usage", text)
				}
				continue
			}
		}
		if exampleCheck {
			if strings.HasPrefix(text, "```") {
				if !exampleBlockOpen {
					exampleBlockOpen = true
				} else {
					exampleBlockOpen = false
					if text != "```" {
						errAt(line, "Expected: %s. Got: %s.", "```", text)
					}
				}
				if exampleBlockOpen && text != "```terraform" {
					errAt(line, "Expected: %s. Got: %s.", "```terraform", text)
				}
				continue
			}
			if exampleBlockOpen && strings.Contains(text, "test") {
				trimmed := strings.TrimSpace(text)
				parts := strings.Split(trimmed, "=")
				key := strings.TrimSpace(parts[0])
				if key == "default" || strings.HasSuffix(key, "name") {
					if len(parts) > 1 {
						if value := strings.TrimSpace(parts[1]); strings.Contains(value, "test") {
							errAt(line, "avoid using 'test' as soon as possable in the example")
						}
					}
				}
			}
			if exampleBlockOpen && strings.Contains(text, "depends_on") {
				trimmed := strings.TrimSpace(text)
				parts := strings.Split(trimmed, "=")
				if key := strings.TrimSpace(parts[0]); key == "depends_on" {
					errAt(line, "avoid using 'depends_on' as soon as possable in the example")
				}
			}
			if category == pageCategoryFunction &&
				(strings.HasPrefix(text, "## Signature") || strings.HasPrefix(text, "## Arguments") || strings.HasPrefix(text, "## Return Type")) {
				exampleCheck = false
				if exampleBlockOpen {
					errAt(line, "example block has not been closed.")
				}
				continue
			}
			if strings.HasPrefix(text, "## Argument Reference") || strings.HasSuffix(text, "Argument Reference") {
				exampleCheck = false
				argumentCheck = true
				if exampleBlockOpen {
					errAt(line, "example block has not been closed.")
				}
				if text != "## Argument Reference" {
					errAt(line, "Expected: %s. Got: %s.", "## Argument Reference", text)
				}
				continue
			}
			if !argumentCheck && strings.HasPrefix(text, "## Attributes Reference") || strings.HasSuffix(text, "Attributes Reference") {
				exampleCheck = false
				attributesCheck = true
				if text != "## Attributes Reference" {
					errAt(line, "Expected: %s. Got: %s.", "## Attributes Reference", text)
				}
				continue
			}
		}
		if argumentCheck {
			if strings.HasPrefix(text, "* `") {
				parts := strings.Split(strings.Split(text, ")")[0], "(")
				for i, tag := range strings.Split(parts[len(parts)-1], ",") {
					if strings.HasPrefix(tag, " ") {
						if i == 0 {
							errAt(line, "please remove redundant space prefix for %s. ", tag)
						}
					} else if i > 0 {
						errAt(line, "missing space prefix for %s. ", tag)
					}
					if strings.HasSuffix(tag, " ") {
						errAt(line, "please remove redundant space suffix for %s.", tag)
					}
				}
				continue
			}
			if strings.HasPrefix(text, "###") {
				if strings.HasPrefix(text, "### ") && !doc.InFence(line) &&
					sectionTitleAtLevel(doc, line, 2) == "Argument Reference" {
					if prev, missing := missingBlockSeparator(lines, idx); missing {
						errAt(line, "Expected: %s before block heading %s. Got: %s.", "---", text, prev)
					}
				}
				parts := strings.Split(text, " ")
				block := strings.ToLower(parts[len(parts)-1])
				if len(parts) > 2 ||
					(strings.HasPrefix(block, "`") && !strings.HasSuffix(block, "`")) ||
					(!strings.HasPrefix(block, "`") && strings.HasSuffix(block, "`")) {
					block = strings.Trim(block, "`")
					errAt(line, "Expected: %s. Got: %s.", "### `"+block+"`", text)
				}
				block = strings.Trim(block, "`")
				blockParts := strings.Split(block, "-")
				blockLink := fmt.Sprintf("[`%s`](#%s)", blockParts[len(blockParts)-1], block)
				if !strings.Contains(docsContent, blockLink) {
					errAt(line, "missing link for block `%s`. Expected link like: See %s below.", block, blockLink)
				}
				continue
			}
			if strings.HasPrefix(text, "## Argument Reference") || strings.HasSuffix(text, "Argument Reference") {
				argumentCheck = false
				attributesCheck = true
				if text != "## Attributes Reference" {
					errAt(line, "Expected: %s. Got: %s.", "## Attributes Reference", text)
				}
				continue
			}
			if strings.HasPrefix(text, "## Attributes Reference") || strings.HasSuffix(text, "Attributes Reference") {
				argumentCheck = false
				attributesCheck = true
				if text != "## Attributes Reference" {
					errAt(line, "Expected: %s. Got: %s.", "## Attributes Reference", text)
				}
				continue
			}
		}

		if attributesCheck {
			if strings.HasPrefix(text, "### ") {
				if !doc.InFence(line) && sectionTitleAtLevel(doc, line, 2) == "Attributes Reference" {
					if prev, missing := missingBlockSeparator(lines, idx); missing {
						errAt(line, "Expected: %s before block heading %s. Got: %s.", "---", text, prev)
					}
				}
				continue
			}
			if strings.HasPrefix(text, "## Timeout") || strings.HasSuffix(text, "Timeouts") || strings.HasSuffix(text, "Timeout") {
				attributesCheck = false
				timeoutCheck = true
				if text != "## Timeouts" {
					errAt(line, "Expected: %s. Got: %s.", "## Timeouts", text)
				}
				continue
			}
			if strings.HasPrefix(text, "## Import") || strings.HasSuffix(text, "Import") {
				attributesCheck = false
				importCheck = true
				if text != "## Import" {
					errAt(line, "Expected: %s. Got: %s.", "## Import", text)
				}
				continue
			}
		}

		if timeoutCheck {
			if strings.HasPrefix(text, "## Import") || strings.HasSuffix(text, "Import") {
				timeoutCheck = false
				importCheck = true
				if text != "## Import" {
					errAt(line, "Expected: %s. Got: %s.", "## Import", text)
				}
				continue
			}
		}

		if importCheck {
			if !importBlockOpen && strings.Contains(text, "terraform import") {
				errAt(line-1, "Expected: %s.", "```shell")
				break scan
			}
			if strings.HasPrefix(text, "```") {
				if !importBlockOpen {
					importBlockOpen = true
				} else {
					importBlockOpen = false
					if text != "```" {
						errAt(line, "Expected: %s. Got: %s.", "```", text)
					}
				}
				if importBlockOpen && text != "```shell" && text != "```terraform" {
					errAt(line, "Expected: %s or %s. Got: %s.", "```shell", "```terraform", text)
				}
				continue
			}
		}
	}
	if importBlockOpen {
		errAt(0, "Error: import block has not been closed.")
	}
	if !deprecatedNoteSeen && declaresTypeLevelDeprecation(pi, resourceName, kind) {
		errAt(0, "%s is deprecated in the provider schema (DeprecationMessage); the description must keep a \"-> **DEPRECATED:**\" statement.", resourceName)
	}
	return results
}

// missingBlockSeparator reports whether the heading at lines[idx] has no ---
// thematic break above it. Blank lines between the break and the heading are
// allowed; prev is the nearest non-blank line above for the diagnostic.
func missingBlockSeparator(lines []string, idx int) (prev string, missing bool) {
	for j := idx - 1; j >= 0; j-- {
		if strings.TrimSpace(lines[j]) == "" {
			continue
		}
		prev = lines[j]
		break
	}
	return prev, strings.TrimSpace(prev) != "---"
}

// docKind identifies which provider form a document describes.
type docKind int

const (
	kindUnknown docKind = iota
	kindResource
	kindDataSource
	kindEphemeral
	kindList
	kindAction
)

func sectionsForKind(kind docKind) map[string]bool {
	switch kind {
	case kindResource:
		return map[string]bool{"SDKResources": true, "Resources": true}
	case kindDataSource:
		return map[string]bool{"SDKDataSources": true, "DataSources": true}
	case kindEphemeral:
		return map[string]bool{"EphemeralResources": true}
	case kindList:
		return map[string]bool{"ListResources": true}
	case kindAction:
		return map[string]bool{"Actions": true}
	}
	return nil
}

type pageCategory int

const (
	pageCategoryObject pageCategory = iota
	pageCategoryEphemeral
	pageCategoryFunction
	pageCategoryGuide
)

// classifyPage derives the page category from the directory that owns the
// page. Both published suffixes (.html.markdown and .html.md) resolve to the
// same page name.
func classifyPage(docsFileName string) (pageCategory, string) {
	parts := strings.Split(docsFileName, "/")
	fileName := parts[len(parts)-1]
	pageName := strings.TrimSuffix(strings.TrimSuffix(fileName, ".html.markdown"), ".html.md")
	if len(parts) < 2 {
		return pageCategoryGuide, pageName
	}
	switch parts[len(parts)-2] {
	case "e", "ephemeral-resources":
		return pageCategoryEphemeral, pageName
	case "functions":
		return pageCategoryFunction, pageName
	case "guides":
		return pageCategoryGuide, pageName
	default:
		return pageCategoryObject, pageName
	}
}

// subcategoryMessage returns the mismatch text for a page whose frontmatter
// subcategory does not match the Category declared by its owning service
// package, or "" when the page needs no reconciliation.
func subcategoryMessage(pi *providerIndex, resourceName string, kind docKind, seen bool, value string) string {
	switch kind {
	case kindResource, kindDataSource, kindEphemeral, kindList, kindAction:
	default:
		return ""
	}
	registered := pi.find(resourceName, kind)
	if registered == nil {
		return ""
	}
	owner := filepath.Base(registered.definitionDir)
	expected, declared := pi.categories[owner]
	if !declared {
		return ""
	}
	switch {
	case expected == "" && seen:
		return fmt.Sprintf("Expected: no subcategory line for %s (package %q is grouped with the global pages). Got: subcategory: %q.", resourceName, owner, value)
	case expected != "" && !seen:
		return fmt.Sprintf("Expected: subcategory: %q for %s (package %q). Got: missing.", expected, resourceName, owner)
	case expected != "" && value != expected:
		return fmt.Sprintf("Expected: subcategory: %q for %s (package %q). Got: subcategory: %q.", expected, resourceName, owner, value)
	}
	return ""
}
