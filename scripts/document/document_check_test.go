package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func resourceDocument(resourceName string) []string {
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

func validResourceDocument() []string {
	return resourceDocument("alicloud_demo")
}

func writeResourceDocument(t *testing.T, lines []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "demo.html.markdown")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write document: %v", err)
	}
	return path
}

func TestUnitDocumentCheckAcceptsValidResourcePage(t *testing.T) {
	if code := checkDocument(writeResourceDocument(t, validResourceDocument())); code != 0 {
		t.Fatalf("valid resource page rejected with exit code %d", code)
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
	if code := checkDocument(writeResourceDocument(t, document)); code != 1 {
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
	if code := checkDocument(writeResourceDocument(t, document)); code != 1 {
		t.Fatalf("page with a non-terraform example fence returned exit code %d, want 1", code)
	}
}

// writeProviderFixture builds a minimal provider source tree holding one
// service package registration, as expected under alicloud/service, and
// returns its root. The checker reads these files as text, so the fixture
// does not need to compile.
func writeProviderFixture(t *testing.T, register, definition string) string {
	t.Helper()
	root := t.TempDir()
	pkg := filepath.Join(root, "alicloud", "service", "demopkg")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatalf("create fixture package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "register.go"), []byte(register), 0o644); err != nil {
		t.Fatalf("write register.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "resource.go"), []byte(definition), 0o644); err != nil {
		t.Fatalf("write resource.go: %v", err)
	}
	return root
}

func withProviderRoot(t *testing.T, root string) {
	t.Helper()
	original := providerRoot
	providerRoot = root
	t.Cleanup(func() { providerRoot = original })
}

func writeNamedDocument(t *testing.T, name string, lines []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write document: %v", err)
	}
	return path
}

func deprecatedResourceDocument() []string {
	document := resourceDocument("alicloud_deprecated")
	for i, line := range document {
		if strings.HasPrefix(line, "-> **NOTE:** Available since v") {
			document[i] = "-> **DEPRECATED:** This resource has been deprecated from v1.2.0."
		}
	}
	return document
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

func TestUnitDocumentCheckRejectsMissingDeprecatedNoteForDeprecatedType(t *testing.T) {
	root := writeProviderFixture(t, sdkRegister, sdkDeprecatedDefinition)
	withProviderRoot(t, root)
	// The page only states an Available note although the schema declares a
	// type-level DeprecationMessage, as in alicloud_cms_service.
	if code := checkDocument(writeNamedDocument(t, "deprecated.html.markdown", resourceDocument("alicloud_deprecated"))); code != 1 {
		t.Fatalf("page without a DEPRECATED note for a deprecated type returned exit code %d, want 1", code)
	}
}

func TestUnitDocumentCheckAcceptsDeprecatedNoteForDeprecatedType(t *testing.T) {
	root := writeProviderFixture(t, sdkRegister, sdkDeprecatedDefinition)
	withProviderRoot(t, root)
	if code := checkDocument(writeNamedDocument(t, "deprecated.html.markdown", deprecatedResourceDocument())); code != 0 {
		t.Fatalf("page with a DEPRECATED note for a deprecated type returned exit code %d, want 0", code)
	}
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

func TestUnitDocumentCheckRejectsMissingDeprecatedNoteForDeprecatedFrameworkType(t *testing.T) {
	root := writeProviderFixture(t, frameworkRegister, frameworkDeprecatedDefinition)
	withProviderRoot(t, root)
	if code := checkDocument(writeNamedDocument(t, "deprecated.html.markdown", resourceDocument("alicloud_deprecated"))); code != 1 {
		t.Fatalf("page without a DEPRECATED note for a deprecated framework type returned exit code %d, want 1", code)
	}
}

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

func TestUnitDocumentCheckAcceptsAvailableNoteForNonDeprecatedType(t *testing.T) {
	root := writeProviderFixture(t, sdkRegister, sdkPlainDefinition)
	withProviderRoot(t, root)
	// An ordinary Available note stays valid when the type is not deprecated;
	// the attribute-level Deprecated: field must not trigger the check.
	if code := checkDocument(writeNamedDocument(t, "deprecated.html.markdown", resourceDocument("alicloud_deprecated"))); code != 0 {
		t.Fatalf("page with an Available note for a non-deprecated type returned exit code %d, want 0", code)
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

func TestUnitDocumentCheckRejectsMissingDeprecatedNoteForRegisteredDataSource(t *testing.T) {
	root := writeProviderFixture(t, multiLineRegister, sdkDeprecatedDefinition)
	withProviderRoot(t, root)
	if code := checkDocument(writeNamedDocument(t, "deprecated.html.markdown", resourceDocument("alicloud_deprecated"))); code != 1 {
		t.Fatalf("page without a DEPRECATED note for a deprecated data source returned exit code %d, want 1", code)
	}
}
