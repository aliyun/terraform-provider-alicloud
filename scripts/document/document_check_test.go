package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validResourceDocument() []string {
	return []string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Alicloud: alicloud_demo"`,
		"description: |-",
		"  Provides a Alicloud Demo resource.",
		"---",
		"",
		"# alicloud_demo",
		"",
		"-> **NOTE:** Available since v1.0.0.",
		"",
		"## Example Usage",
		"",
		"```terraform",
		`resource "alicloud_demo" "example" {`,
		`  name = "example"`,
		"}",
		"```",
		"",
		"## Argument Reference",
		"",
		"The following arguments are supported:",
		"",
		"* `name` - (Required) The name.",
		"",
		"## Attributes Reference",
		"",
		"* `id` - The ID of the resource.",
		"",
		"## Timeouts",
		"",
		"## Import",
		"",
		"```shell",
		"terraform import alicloud_demo.example <id>",
		"```",
	}
}

func validEphemeralDocument() []string {
	document := validResourceDocument()
	for i, line := range document {
		if line == "# alicloud_demo" {
			document[i] = "# Ephemeral: alicloud_demo"
			break
		}
	}
	return document
}

func validFunctionDocument() []string {
	return []string{
		"---",
		`subcategory: ""`,
		`layout: "alicloud"`,
		`page_title: "Alibaba Cloud: arn_build"`,
		"description: |-",
		"  Builds an ARN from its constituent parts.",
		"---",
		"",
		"# Function: arn_build",
		"",
		"-> **NOTE:** Available since v2.0.0-beta3.",
		"",
		"Builds an ARN from its constituent parts.",
		"",
		"## Example Usage",
		"",
		"```terraform",
		`provider "alicloud" {}`,
		"",
		`output "arn" {`,
		`  value = provider::alicloud::arn_build("ecs", "cn-hangzhou", "1234567890", "instance/i-abc")`,
		"}",
		"```",
		"",
		"## Signature",
		"",
		"```text",
		"arn_build(service string, region string, account_id string, resource string) string",
		"```",
		"",
		"## Arguments",
		"",
		"The following arguments are supported:",
		"",
		"* `service` (String) The cloud service that owns the resource.",
		"* `region` (String) The region ID of the resource.",
		"",
		"## Return Type",
		"",
		"This function returns a string.",
	}
}

func validGuideDocument() []string {
	return []string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Alibaba Cloud Account Guide"`,
		`sidebar_current: "docs-alicloud-guide-alicloud-account-guide"`,
		"description: |-",
		"  Sign up Alibaba Cloud and distinguish its type.",
		"---",
		"",
		"# Getting an Alibaba Cloud Account",
		"",
		"The Alibaba Cloud has two accounts: International-Site Account and China-Site Account.",
		"",
		"## Sign Up for an Alibaba Cloud International-Site Account",
		"",
		"To sign up for an International-Site account, visit [Alibaba Cloud International-Site Website](https://www.alibabacloud.com/).",
	}
}

func writeDocument(t *testing.T, relativePath string, lines []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create document directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write document: %v", err)
	}
	return path
}

func TestUnitDocumentCheckAcceptsValidResourcePage(t *testing.T) {
	if code := checkDocument(writeDocument(t, "website/docs/r/demo.html.markdown", validResourceDocument())); code != 0 {
		t.Fatalf("valid resource page rejected with exit code %d", code)
	}
}

func TestUnitDocumentCheckAcceptsValidDataSourcePage(t *testing.T) {
	if code := checkDocument(writeDocument(t, "website/docs/d/demo.html.markdown", validResourceDocument())); code != 0 {
		t.Fatalf("valid data source page rejected with exit code %d", code)
	}
}

func TestUnitDocumentCheckAcceptsValidEphemeralPage(t *testing.T) {
	if code := checkDocument(writeDocument(t, "website/docs/ephemeral-resources/demo.html.markdown", validEphemeralDocument())); code != 0 {
		t.Fatalf("valid ephemeral page rejected with exit code %d", code)
	}
}

func TestUnitDocumentCheckRejectsEphemeralPageWithPlainResourceTitle(t *testing.T) {
	if code := checkDocument(writeDocument(t, "website/docs/ephemeral-resources/demo.html.markdown", validResourceDocument())); code != 1 {
		t.Fatalf("ephemeral page with a plain resource title returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckAcceptsValidFunctionPage(t *testing.T) {
	if code := checkDocument(writeDocument(t, "website/docs/functions/arn_build.html.markdown", validFunctionDocument())); code != 0 {
		t.Fatalf("valid function page rejected with exit code %d", code)
	}
}

func TestUnitDocumentCheckRejectsFunctionPageWithResourcePageTitle(t *testing.T) {
	document := validFunctionDocument()
	for i, line := range document {
		if line == `page_title: "Alibaba Cloud: arn_build"` {
			document[i] = `page_title: "Alicloud: alicloud_arn_build"`
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/functions/arn_build.html.markdown", document)); code != 1 {
		t.Fatalf("function page with a resource page_title returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsNonTerraformExampleFenceOnFunctionPage(t *testing.T) {
	document := validFunctionDocument()
	for i, line := range document {
		if line == "```terraform" {
			document[i] = "```hcl"
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/functions/arn_build.html.markdown", document)); code != 1 {
		t.Fatalf("function page with a non-terraform example fence returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsUnclosedExampleFenceBeforeFunctionSections(t *testing.T) {
	// The example section must still report an unclosed fence when the
	// function page sections terminate it.
	document := validFunctionDocument()
	for i, line := range document {
		if line == "```" {
			document = append(document[:i:i], document[i+1:]...)
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/functions/arn_build.html.markdown", document)); code != 1 {
		t.Fatalf("function page with an unclosed example fence returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckAcceptsBareFileNameAsGuide(t *testing.T) {
	// A bare file name has no owning directory and falls back to the guide
	// classification instead of a broken alicloud_ resource-name template.
	t.Chdir(t.TempDir())
	if err := os.WriteFile("getting-account.html.md", []byte(strings.Join(validGuideDocument(), "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write document: %v", err)
	}
	if code := checkDocument("getting-account.html.md"); code != 0 {
		t.Fatalf("bare guide page name rejected with exit code %d", code)
	}
}

func TestUnitDocumentCheckAcceptsGuidePageWithBusinessTitle(t *testing.T) {
	for _, name := range []string{"getting-account.html.md", "getting-account.html.markdown"} {
		if code := checkDocument(writeDocument(t, "website/docs/guides/"+name, validGuideDocument())); code != 0 {
			t.Fatalf("valid guide page %s rejected with exit code %d", name, code)
		}
	}
}

func TestUnitDocumentCheckRejectsGuidePageWithUnquotedPageTitle(t *testing.T) {
	document := validGuideDocument()
	for i, line := range document {
		if line == `page_title: "Alibaba Cloud Account Guide"` {
			document[i] = `page_title: Alibaba Cloud Account Guide`
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/guides/getting-account.html.md", document)); code != 1 {
		t.Fatalf("guide page with an unquoted page_title returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsGuidePageWithWrongLayout(t *testing.T) {
	document := validGuideDocument()
	for i, line := range document {
		if line == `layout: "alicloud"` {
			document[i] = `layout: "default"`
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/guides/getting-account.html.markdown", document)); code != 1 {
		t.Fatalf("guide page with a wrong layout returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsGuidePageWithChineseSiteLink(t *testing.T) {
	document := validGuideDocument()
	document = append(document, "",
		"For more details, see [Sign up with Alibaba Cloud](https://help.aliyun.com/document_detail/50482.html).")
	if code := checkDocument(writeDocument(t, "website/docs/guides/getting-account.html.md", document)); code != 1 {
		t.Fatalf("guide page with a Chinese site link returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsResourcePageWithGuideTitle(t *testing.T) {
	document := validResourceDocument()
	for i, line := range document {
		switch line {
		case `page_title: "Alicloud: alicloud_demo"`:
			document[i] = `page_title: "Alibaba Cloud Demo Resource Guide"`
		case "# alicloud_demo":
			document[i] = "# Alibaba Cloud Demo Resource Guide"
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/r/demo.html.markdown", document)); code != 1 {
		t.Fatalf("resource page with a guide-style title returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsResourcePageWithWrongObjectName(t *testing.T) {
	document := validResourceDocument()
	for i, line := range document {
		if line == "# alicloud_demo" {
			document[i] = "# alicloud_demo_guide"
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/r/demo.html.markdown", document)); code != 1 {
		t.Fatalf("resource page with a wrong object name returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsMissingVersionNote(t *testing.T) {
	var document []string
	for _, line := range validResourceDocument() {
		if strings.HasPrefix(line, "-> **NOTE:** Available since v") {
			continue
		}
		document = append(document, line)
	}
	if code := checkDocument(writeDocument(t, "website/docs/r/demo.html.markdown", document)); code != 1 {
		t.Fatalf("page without a version note returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckRejectsNonTerraformExampleFence(t *testing.T) {
	document := validResourceDocument()
	for i, line := range document {
		if line == "```terraform" {
			document[i] = "```hcl"
			break
		}
	}
	if code := checkDocument(writeDocument(t, "website/docs/r/demo.html.markdown", document)); code != 1 {
		t.Fatalf("page with a non-terraform example fence returned exit code %d, want 1", code)
	}
}
