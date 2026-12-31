package rules

import (
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"
)

func resourceDocLines(resourceName string) []string {
	return []string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Alicloud: ` + resourceName + `"`,
		"description: |-",
		"  Provides a Alicloud resource.",
		"---",
		"",
		"# " + resourceName,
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

func ephemeralDocLines(resourceName string) []string {
	lines := resourceDocLines(resourceName)
	for i, line := range lines {
		if line == "# "+resourceName {
			lines[i] = "# Ephemeral: " + resourceName
			break
		}
	}
	return lines
}

func deprecatedResourceDocLines(resourceName string) []string {
	lines := resourceDocLines(resourceName)
	for i, line := range lines {
		if strings.HasPrefix(line, "-> **NOTE:** Available since v") {
			lines[i] = "-> **DEPRECATED:** This resource has been deprecated from v1.2.0."
		}
	}
	return lines
}

func deprecatedEphemeralDocLines(resourceName string) []string {
	lines := ephemeralDocLines(resourceName)
	for i, line := range lines {
		if strings.HasPrefix(line, "-> **NOTE:** Available since v") {
			lines[i] = "-> **DEPRECATED:** This ephemeral resource has been deprecated from v1.2.0."
		}
	}
	return lines
}

func functionDocLines() []string {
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

func guideDocLines() []string {
	return []string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Alibaba Cloud Account Guide"`,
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

func withSubcategoryLine(lines []string, line string) []string {
	augmented := make([]string, 0, len(lines)+1)
	for _, current := range lines {
		augmented = append(augmented, current)
		if strings.HasPrefix(current, "page_title:") {
			augmented = append(augmented, line)
		}
	}
	return augmented
}

func contentFindings(t *testing.T, path string, lines []string, repoDir string) []doccheck.Result {
	t.Helper()
	doc := parseRuleDoc(t, path, lines)
	return Content{}.Check(&doccheck.Context{Doc: doc, Mode: doccheck.ModeAll, RepoDir: repoDir})
}

func expectClean(t *testing.T, name string, results []doccheck.Result) {
	t.Helper()
	if len(results) != 0 {
		t.Fatalf("%s: expected clean page, got %+v", name, results)
	}
}

func expectErrorContaining(t *testing.T, name string, results []doccheck.Result, sub string) {
	t.Helper()
	if len(results) == 0 {
		t.Fatalf("%s: expected an error containing %q, got none", name, sub)
	}
	if !hasMessageContaining(results, sub) {
		t.Fatalf("%s: expected an error containing %q, got %+v", name, sub, results)
	}
}

func TestContentAcceptsValidPages(t *testing.T) {
	cases := []struct {
		name string
		path string
		doc  []string
	}{
		{"resource", "website/docs/r/demo.html.markdown", resourceDocLines("alicloud_demo")},
		{"data source", "website/docs/d/demo.html.markdown", resourceDocLines("alicloud_demo")},
		{"ephemeral", "website/docs/ephemeral-resources/demo.html.markdown", ephemeralDocLines("alicloud_demo")},
		{"function", "website/docs/functions/arn_build.html.markdown", functionDocLines()},
		{"guide markdown", "website/docs/guides/getting-account.html.markdown", guideDocLines()},
		{"guide md", "website/docs/guides/getting-account.html.md", guideDocLines()},
		{"bare guide", "getting-account.html.md", guideDocLines()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectClean(t, tc.name, contentFindings(t, tc.path, tc.doc, ""))
		})
	}
}

func TestContentSkipsProviderIndexPage(t *testing.T) {
	lines := []string{
		"---",
		`layout: "alicloud"`,
		`page_title: "Provider: alicloud"`,
		"description: |-",
		"  The Alicloud provider.",
		"---",
		"",
		"# Alibaba Cloud Provider",
		"",
		"## Example Usage",
		"",
		"```shell",
		"echo hi",
		"```",
	}
	expectClean(t, "provider index", contentFindings(t, providerIndexPage, lines, ""))
}

func TestContentAcceptsIdentityImport(t *testing.T) {
	document := resourceDocLines("alicloud_demo")
	for i, line := range document {
		if line != "## Import" {
			continue
		}
		document = append(document[:i+1], "",
			"```terraform",
			"import {",
			"  to = alicloud_demo.example",
			"  identity = {",
			"    name = \"example\"",
			"  }",
			"}",
			"```",
			"",
			"### Identity Schema",
			"",
			"#### Required",
			"",
			"* `name` (String) The name.",
			"",
			"```shell",
			"terraform import alicloud_demo.example <id>",
			"```",
		)
		break
	}
	expectClean(t, "identity import", contentFindings(t, "website/docs/r/demo.html.markdown", document, ""))
}

func TestContentRejectsFrontmatterAndTitleDefects(t *testing.T) {
	cases := []struct {
		name string
		path string
		edit func([]string) []string
		want string
	}{
		{
			"sidebar_current",
			"website/docs/r/demo.html.markdown",
			func(lines []string) []string {
				return append(append(append([]string{}, lines[:3]...),
					`sidebar_current: "docs-alicloud-resource-demo"`), lines[3:]...)
			},
			"no sidebar_current field",
		},
		{
			"ephemeral plain resource title",
			"website/docs/ephemeral-resources/demo.html.markdown",
			func([]string) []string { return resourceDocLines("alicloud_demo") },
			"# Ephemeral: alicloud_demo",
		},
		{
			"function resource page_title",
			"website/docs/functions/arn_build.html.markdown",
			func(lines []string) []string {
				return replaceLine(lines, `page_title: "Alibaba Cloud: arn_build"`, `page_title: "Alicloud: alicloud_arn_build"`)
			},
			"Alibaba Cloud: arn_build",
		},
		{
			"function non-terraform fence",
			"website/docs/functions/arn_build.html.markdown",
			func(lines []string) []string {
				return replaceLine(lines, "```terraform", "```hcl")
			},
			"```terraform",
		},
		{
			"resource non-terraform fence",
			"website/docs/r/demo.html.markdown",
			func(lines []string) []string {
				return replaceLine(lines, "```terraform", "```hcl")
			},
			"```terraform",
		},
		{
			"unclosed example fence before function sections",
			"website/docs/functions/arn_build.html.markdown",
			func(lines []string) []string {
				for i, line := range lines {
					if line == "```" {
						return append(lines[:i:i], lines[i+1:]...)
					}
				}
				return lines
			},
			"example block has not been closed",
		},
		{
			"guide unquoted page_title",
			"website/docs/guides/getting-account.html.md",
			func(lines []string) []string {
				return replaceLine(lines, `page_title: "Alibaba Cloud Account Guide"`, `page_title: Alibaba Cloud Account Guide`)
			},
			`page_title: "<non-empty guide title>"`,
		},
		{
			"guide wrong layout",
			"website/docs/guides/getting-account.html.markdown",
			func(lines []string) []string {
				return replaceLine(lines, `layout: "alicloud"`, `layout: "default"`)
			},
			`layout: "alicloud"`,
		},
		{
			"guide chinese site link",
			"website/docs/guides/getting-account.html.md",
			func(lines []string) []string {
				return append(lines, "",
					"For more details, see [Sign up with Alibaba Cloud](https://help.aliyun.com/document_detail/50482.html).")
			},
			"https://www.alibabacloud.com/help",
		},
		{
			"resource page with guide title",
			"website/docs/r/demo.html.markdown",
			func(lines []string) []string {
				lines = replaceLine(lines, `page_title: "Alicloud: alicloud_demo"`, `page_title: "Alibaba Cloud Demo Resource Guide"`)
				return replaceLine(lines, "# alicloud_demo", "# Alibaba Cloud Demo Resource Guide")
			},
			`page_title: "Alicloud: alicloud_demo"`,
		},
		{
			"resource wrong object name",
			"website/docs/r/demo.html.markdown",
			func(lines []string) []string {
				return replaceLine(lines, "# alicloud_demo", "# alicloud_demo_guide")
			},
			"# alicloud_demo",
		},
		{
			"missing version note",
			"website/docs/r/demo.html.markdown",
			func(lines []string) []string {
				out := make([]string, 0, len(lines))
				for _, line := range lines {
					if strings.HasPrefix(line, "-> **NOTE:** Available since v") {
						continue
					}
					out = append(out, line)
				}
				return out
			},
			"missing available or deprecated verison info.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var base []string
			if strings.Contains(tc.path, "functions") {
				base = functionDocLines()
			} else if strings.Contains(tc.path, "guides") || tc.path == "getting-account.html.md" {
				base = guideDocLines()
			} else if strings.Contains(tc.path, "ephemeral-resources") {
				base = ephemeralDocLines("alicloud_demo")
			} else {
				base = resourceDocLines("alicloud_demo")
			}
			results := contentFindings(t, tc.path, tc.edit(base), "")
			expectErrorContaining(t, tc.name, results, tc.want)
		})
	}
}

func replaceLine(lines []string, old, replacement string) []string {
	out := make([]string, len(lines))
	copy(out, lines)
	for i, line := range out {
		if line == old {
			out[i] = replacement
			break
		}
	}
	return out
}

func insertAfterLine(lines []string, anchor string, extra ...string) []string {
	out := make([]string, 0, len(lines)+len(extra))
	for _, line := range lines {
		out = append(out, line)
		if line == anchor {
			out = append(out, extra...)
		}
	}
	return out
}

func TestContentRequiresSeparatorBeforeBlockHeading(t *testing.T) {
	withArgBlock := func(separator bool) []string {
		lines := replaceLine(resourceDocLines("alicloud_demo"),
			"* `name` - (Required) The name.",
			"* `name` - (Required) The name. See [`nested`](#nested) below.")
		extra := []string{"", "### `nested`", "", "* `mode` - (Optional) The mode."}
		if separator {
			extra = []string{"", "---", "", "### `nested`", "", "* `mode` - (Optional) The mode."}
		}
		return insertAfterLine(lines, "* `name` - (Required) The name. See [`nested`](#nested) below.", extra...)
	}
	withAttrBlock := func(separator bool) []string {
		extra := []string{"", "### `nested`", "", "* `mode` - The mode."}
		if separator {
			extra = []string{"", "---", "", "### `nested`", "", "* `mode` - The mode."}
		}
		return insertAfterLine(resourceDocLines("alicloud_demo"), "* `id` - The ID of the resource.", extra...)
	}
	cases := []struct {
		name      string
		doc       []string
		wantError bool
	}{
		{"argument block separated", withArgBlock(true), false},
		{"argument block unseparated", withArgBlock(false), true},
		{"attribute block separated", withAttrBlock(true), false},
		{"attribute block unseparated", withAttrBlock(false), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			results := contentFindings(t, "website/docs/r/demo.html.markdown", tc.doc, "")
			if tc.wantError {
				expectErrorContaining(t, tc.name, results, "Expected: --- before block heading")
			} else {
				expectClean(t, tc.name, results)
			}
		})
	}
}

const sdkRegister = `package demopkg

func init() {
	conns.ServicePackages = append(conns.ServicePackages, &conns.ServicePackage{
		SDKResources: []*conns.SDKResource{
			{
				TypeName: "alicloud_deprecated",
				Factory:  NewDeprecatedResource,
			},
		},
	})
}
`

const sdkDeprecatedDefinition = `package demopkg

func NewDeprecatedResource() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 1,
		DeprecationMessage: "This resource has been deprecated since v1.2.0.",
	}
}
`

func TestContentRejectsMissingDeprecatedNoteForDeprecatedType(t *testing.T) {
	root := writeFixtureFiles(t, map[string]string{
		"alicloud/service/demopkg/register.go": sdkRegister,
		"alicloud/service/demopkg/resource.go": sdkDeprecatedDefinition,
	})
	results := contentFindings(t, "website/docs/r/deprecated.html.markdown", resourceDocLines("alicloud_deprecated"), root)
	expectErrorContaining(t, "missing deprecated note", results, "deprecated in the provider schema")
	expectClean(t, "deprecated page",
		contentFindings(t, "website/docs/r/deprecated.html.markdown", deprecatedResourceDocLines("alicloud_deprecated"), root))
}

const frameworkRegister = `package demopkg

func init() {
	conns.ServicePackages = append(conns.ServicePackages, &conns.ServicePackage{
		Resources: []*conns.Resource{
			{
				TypeName: "alicloud_deprecated",
				Factory:  NewDeprecatedResource,
			},
		},
	})
}
`

const frameworkDeprecatedDefinition = `package demopkg

func NewDeprecatedResource() func() resource.Resource {
	return func() resource.Resource {
		return &deprecatedResource{}
	}
}

func (r *deprecatedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		DeprecationMessage: "This resource has been deprecated since v1.2.0.",
	}
}
`

const frameworkAttributeDefinition = `package demopkg

func NewDeprecatedResource() func() resource.Resource {
	return func() resource.Resource {
		return &deprecatedResource{}
	}
}

func (r *deprecatedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Required:           true,
				DeprecationMessage: "Use is_enabled instead.",
			},
		},
	}
}
`

const frameworkMixedDefinition = `package demopkg

func NewDeprecatedResource() func() resource.Resource {
	return func() resource.Resource {
		return &deprecatedResource{}
	}
}

func (r *deprecatedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		DeprecationMessage: "This resource has been deprecated since v1.2.0.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				DeprecationMessage: "Use is_enabled instead.",
			},
		},
	}
}
`

const sdkPlainDefinition = `package demopkg

func NewDeprecatedResource() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			"status": {
				Type:     schema.TypeString,
				Deprecated: "Use is_default instead.",
			},
		},
	}
}
`

func TestContentReconcilesDeprecationByDefinitionShape(t *testing.T) {
	cases := []struct {
		name       string
		register   string
		definition string
		wantError  bool
	}{
		{"framework type-level", frameworkRegister, frameworkDeprecatedDefinition, true},
		{"framework attribute-level only", frameworkRegister, frameworkAttributeDefinition, false},
		{"framework mixed levels", frameworkRegister, frameworkMixedDefinition, true},
		{"sdk attribute-level only", sdkRegister, sdkPlainDefinition, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := writeFixtureFiles(t, map[string]string{
				"alicloud/service/demopkg/register.go": tc.register,
				"alicloud/service/demopkg/resource.go": tc.definition,
			})
			results := contentFindings(t, "website/docs/r/deprecated.html.markdown", resourceDocLines("alicloud_deprecated"), root)
			if tc.wantError {
				expectErrorContaining(t, tc.name, results, "deprecated in the provider schema")
			} else {
				expectClean(t, tc.name, results)
			}
		})
	}
}

const multiLineRegister = `package demopkg

func init() {
	conns.ServicePackages = append(conns.ServicePackages, &conns.ServicePackage{
		SDKDataSources: []*conns.SDKResource{
			{TypeName: "alicloud_other", Factory: NewOtherDataSource},
			{TypeName: "alicloud_deprecated", Factory: NewDeprecatedResource},
		},
	})
}
`

const sharedNameRegister = `package demopkg

func init() {
	conns.ServicePackages = append(conns.ServicePackages, &conns.ServicePackage{
		SDKResources: []*conns.SDKResource{
			{
				TypeName: "alicloud_shared",
				Factory:  NewSharedResource,
			},
		},
		SDKDataSources: []*conns.SDKDataSource{
			{
				TypeName: "alicloud_shared",
				Factory:  NewSharedDataSource,
			},
		},
	})
}
`

const sharedResourceDeprecated = `package demopkg

func NewSharedResource() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 1,
		DeprecationMessage: "This resource has been deprecated since v1.2.0.",
	}
}
`

const sharedDataSourceDeprecated = `package demopkg

func NewSharedDataSource() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 1,
		DeprecationMessage: "This data source has been deprecated since v1.2.0.",
	}
}
`

func sharedPlainDefinition(factory string) string {
	return "package demopkg\n\nfunc " + factory + `() *schema.Resource {
	return &schema.Resource{
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			"status": {
				Type:     schema.TypeString,
			},
		},
	}
}
`
}

func TestContentReconcilesSharedTypeNameByKind(t *testing.T) {
	deprecatedResource := writeFixtureFiles(t, map[string]string{
		"alicloud/service/demopkg/register.go":    sharedNameRegister,
		"alicloud/service/demopkg/resource.go":    sharedResourceDeprecated,
		"alicloud/service/demopkg/data_source.go": sharedPlainDefinition("NewSharedDataSource"),
	})
	expectErrorContaining(t, "r page deprecated resource",
		contentFindings(t, "website/docs/r/shared.html.markdown", resourceDocLines("alicloud_shared"), deprecatedResource),
		"deprecated in the provider schema")
	expectClean(t, "d page non-deprecated data source",
		contentFindings(t, "website/docs/d/shared.html.markdown", resourceDocLines("alicloud_shared"), deprecatedResource))

	deprecatedDataSource := writeFixtureFiles(t, map[string]string{
		"alicloud/service/demopkg/register.go":    sharedNameRegister,
		"alicloud/service/demopkg/resource.go":    sharedPlainDefinition("NewSharedResource"),
		"alicloud/service/demopkg/data_source.go": sharedDataSourceDeprecated,
	})
	expectClean(t, "r page non-deprecated resource",
		contentFindings(t, "website/docs/r/shared.html.markdown", resourceDocLines("alicloud_shared"), deprecatedDataSource))
	expectErrorContaining(t, "d page deprecated data source",
		contentFindings(t, "website/docs/d/shared.html.markdown", resourceDocLines("alicloud_shared"), deprecatedDataSource),
		"deprecated in the provider schema")
}

const ephemeralRegister = `package demopkg

func init() {
	conns.ServicePackages = append(conns.ServicePackages, &conns.ServicePackage{
		EphemeralResources: []conns.EphemeralResource{
			{
				TypeName: "alicloud_ephemeral",
				Factory:  NewSharedEphemeral,
			},
		},
	})
}
`

const ephemeralDeprecatedDefinition = `package demopkg

func NewSharedEphemeral() func() ephemeral.Resource {
	return func() ephemeral.Resource {
		return &sharedEphemeral{}
	}
}

func (r *sharedEphemeral) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		DeprecationMessage: "This ephemeral resource has been deprecated since v1.2.0.",
	}
}
`

func TestContentReconcilesEphemeralPageAgainstEphemeralRegistration(t *testing.T) {
	root := writeFixtureFiles(t, map[string]string{
		"alicloud/service/demopkg/register.go": ephemeralRegister,
		"alicloud/service/demopkg/resource.go": ephemeralDeprecatedDefinition,
	})
	const path = "website/docs/ephemeral-resources/ephemeral.html.markdown"
	expectErrorContaining(t, "missing ephemeral deprecated note",
		contentFindings(t, path, ephemeralDocLines("alicloud_ephemeral"), root),
		"deprecated in the provider schema")
	expectClean(t, "deprecated ephemeral page",
		contentFindings(t, path, deprecatedEphemeralDocLines("alicloud_ephemeral"), root))
}

func writeSubcategoryFixture(t *testing.T, pkg, typeName, category string) string {
	t.Helper()
	register := "package " + pkg + "\n\nimport \"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns\"\n\nfunc ServicePackage() conns.ServicePackage {\n\treturn conns.ServicePackage{\n\t\tName: \"" + pkg + "\",\n\t\tCategory: \"" + category + "\",\n\t\tSDKResources: []conns.SDKResource{\n\t\t\t{TypeName: \"" + typeName + "\", Factory: ResourceVpc},\n\t\t},\n\t}\n}\n"
	return writeFixtureFiles(t, map[string]string{
		"alicloud/service/" + pkg + "/register.go": register,
		"alicloud/service/" + pkg + "/resource.go": "package " + pkg + "\n",
	})
}

func TestContentReconcilesSubcategoryAgainstOwningPackage(t *testing.T) {
	root := writeSubcategoryFixture(t, "vpc", "alicloud_vpc", "VPC")
	const path = "website/docs/r/vpc.html.markdown"
	expectClean(t, "declared subcategory",
		contentFindings(t, path, withSubcategoryLine(resourceDocLines("alicloud_vpc"), `subcategory: "VPC"`), root))
	expectErrorContaining(t, "wrong subcategory",
		contentFindings(t, path, withSubcategoryLine(resourceDocLines("alicloud_vpc"), `subcategory: "Vpc"`), root),
		`Expected: subcategory: "VPC"`)
	expectErrorContaining(t, "missing subcategory",
		contentFindings(t, path, resourceDocLines("alicloud_vpc"), root),
		`Got: missing.`)
}
