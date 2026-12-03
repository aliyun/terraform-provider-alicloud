package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

func TestImportCapabilitiesFCExample(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_oss_bucket_object","name":"code","instances":[{"attributes":{"id":"code.zip"}}]},
{"mode":"managed","type":"alicloud_fcv3_function","name":"default","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":"function-id"}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	// Exercise real provider registration and real documentation, without credentials.
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(filepath.Join("..", "..")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	if err := generateImportConfig(dir, filepath.Join("website", "docs", "r")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "oss_bucket_object") || !strings.Contains(string(got), "alicloud_fcv3_function.default-import") {
		t.Fatalf("wrong import selection: %s", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "import-capabilities.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report ImportCapabilityReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Selected) != 1 || len(report.Skipped) != 1 || report.Skipped[0].Address != "alicloud_oss_bucket_object.code" {
		t.Fatalf("unexpected capability report: %+v", report)
	}
	after, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if err != nil || string(after) != state {
		t.Fatal("import selection changed cleanup state")
	}
}

func TestFrameworkAndLegacyImportSelection(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_ecs_snapshot_lock","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":"lock-id"}}]},
{"mode":"managed","type":"alicloud_maxcompute_project","name":"example","instances":[{"attributes":{"id":"project-id"}}]},
{"mode":"managed","type":"alicloud_oss_bucket_object","name":"code","instances":[{"attributes":{"id":"code.zip"}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	// A custom directory must be honored even when cwd is not the repository root.
	if err := os.WriteFile(filepath.Join(dir, "oss_bucket_object.html.markdown"), []byte("# OSS Object\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateImportConfig(dir, dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "alicloud_ecs_snapshot_lock.example-import") || strings.Contains(string(got), "maxcompute") || strings.Contains(string(got), "oss_bucket_object") {
		t.Fatalf("unexpected imports: %s", got)
	}
}

func TestImportCapabilitiesFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name         string
		capabilities map[string]bool
		doc          string
		want         string
	}{
		{"unknown", map[string]bool{}, "", "capability unknown"},
		{"lost importer", map[string]bool{"alicloud_test": false}, "## Import\n", "documents Import support"},
		{"missing docs", map[string]bool{"alicloud_test": false}, "", "checking import contract"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(`{"resources":[{"mode":"managed","type":"alicloud_test","name":"example"}]}`), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.doc != "" {
				if err := os.WriteFile(filepath.Join(dir, "test.html.markdown"), []byte(tc.doc), 0600); err != nil {
					t.Fatal(err)
				}
			}
			err := generateImportConfigWithCapabilities(dir, dir, tc.capabilities)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
			if _, err := os.Stat(filepath.Join(dir, "import.tf")); !os.IsNotExist(err) {
				t.Fatal("failure emitted import configuration")
			}
		})
	}
}

func TestImportPreservesAccountAlias(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_test","name":"owner","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"].owner","instances":[{"attributes":{"id":"share"}}]},
{"mode":"managed","type":"alicloud_test","name":"receiver","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"].receiver","instances":[{"attributes":{"id":"accept"}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateImportConfigWithCapabilities(dir, dir, map[string]bool{"alicloud_test": true}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, diags := hclsyntax.ParseConfig(got, "import.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatal(diags.Error())
	}
	blocks := parsed.Body.(*hclsyntax.Body).Blocks
	if len(blocks) != 2 {
		t.Fatalf("expected two imports: %s", got)
	}
	for i, alias := range []string{"owner", "receiver"} {
		attr := blocks[i].Body.Attributes["provider"]
		if attr == nil {
			t.Fatalf("missing provider: %s", got)
		}
		traversal, d := hcl.AbsTraversalForExpr(attr.Expr)
		if d.HasErrors() || len(traversal) != 2 || traversal.RootName() != "alicloud" || traversal[1].(hcl.TraverseAttr).Name != alias {
			t.Fatalf("wrong binding: %s", got)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if string(after) != state {
		t.Fatal("cleanup state was modified")
	}
}

func TestImportProviderReferenceRejectsUnrepresentableBindings(t *testing.T) {
	for _, address := range []string{"", `module.child.provider["registry.terraform.io/aliyun/alicloud"].receiver`, `provider["registry.terraform.io/aliyun/alicloud"].bad.alias`, `provider["example.com/other/cloud"]`} {
		if _, err := importProviderReference(address); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	if got, err := importProviderReference(`provider["registry.terraform.io/aliyun/alicloud"]`); err != nil || got != "alicloud" {
		t.Fatalf("default binding: %q %v", got, err)
	}
}

func TestParseDocumentedManualImportFields(t *testing.T) {
	md := `
# alicloud_apig_gateway

## Argument Reference

The following arguments are supported:

* ` + "`log_config`" + ` - (Optional, Set) Log config. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**
* ` + "`zone_config`" + ` - (Required, Set) Zone selection option. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**
* ` + "`payment_type`" + ` - (Required, ForceNew) Payment type.
* ` + "`multiline_secret`" + ` - (Required, Sensitive) Secret value.
  -> **NOTE:** This parameter is not returned by the API and must be manually configured after import.

---

### ` + "`zone_config`" + `

* ` + "`select_option`" + ` - (Required) This parameter is not returned by the API and must be manually configured after import.
`
	got := parseDocumentedManualImportFields(md)
	if len(got) != 2 || got[0] != "zone_config" || got[1] != "multiline_secret" {
		t.Fatalf("unexpected parsed fields: %#v", got)
	}
}

func TestPatchGeneratedConfigRestoresBlocksAndAttributes(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}

	gatewayDoc := `## Argument Reference

* ` + "`zone_config`" + ` - (Required, Set) Zone config. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**
* ` + "`payment_type`" + ` - (Required, ForceNew) Payment type.
`
	policyDoc := `## Argument Reference

* ` + "`attach_resource_ids`" + ` - (Required, ForceNew, List) Mount point IDs. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**
* ` + "`attach_resource_type`" + ` - (Required, ForceNew) Mount point type. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**
`
	if err := os.WriteFile(filepath.Join(docsDir, "apig_gateway.html.markdown"), []byte(gatewayDoc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "apig_policy.html.markdown"), []byte(policyDoc), 0644); err != nil {
		t.Fatal(err)
	}

	mainTf := `
resource "alicloud_apig_gateway" "default" {
  payment_type = "PayAsYouGo"
  zone_config {
    select_option = "Auto"
  }
}

resource "alicloud_apig_policy" "default" {
  policy_class_name    = "Cors"
  policy_config        = "{}"
  attach_resource_type = "GatewayService"
  attach_resource_ids  = [alicloud_apig_service.default.id]
}
`
	generateTf := `
resource "alicloud_apig_gateway" "default-import" {
  payment_type = "PayAsYouGo"
}

resource "alicloud_apig_policy" "default-import" {
  policy_class_name = "Cors"
  policy_config     = "{}"
}
`
	importMap := `{
  "alicloud_apig_gateway.default-import": {"type": "alicloud_apig_gateway", "name": "default"},
  "alicloud_apig_policy.default-import": {"type": "alicloud_apig_policy", "name": "default"}
}`
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(mainTf), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "generate.tf"), []byte(generateTf), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, importMapFilename), []byte(importMap), 0644); err != nil {
		t.Fatal(err)
	}

	applied, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("patchGeneratedConfig error: %v", err)
	}
	want := []string{
		"alicloud_apig_gateway.default-import.zone_config",
		"alicloud_apig_policy.default-import.attach_resource_ids",
		"alicloud_apig_policy.default-import.attach_resource_type",
	}
	if strings.Join(applied, ",") != strings.Join(want, ",") {
		t.Fatalf("applied=%v, want=%v", applied, want)
	}

	patchedBytes, err := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if err != nil {
		t.Fatal(err)
	}
	patched := string(patchedBytes)

	// Patched HCL must parse cleanly with hclsyntax.
	if _, diags := hclsyntax.ParseConfig(patchedBytes, "generate.tf", hcl.InitialPos); diags.HasErrors() {
		t.Fatalf("patched generate.tf failed hclsyntax parse: %s\n%s", diags.Error(), patched)
	}

	for _, needle := range []string{
		`select_option = "Auto"`,
		`ignore_changes = [zone_config]`,
		`attach_resource_ids  = [alicloud_apig_service.default.id]`,
		`attach_resource_type = "GatewayService"`,
		`ignore_changes = [attach_resource_ids, attach_resource_type]`,
	} {
		if !strings.Contains(patched, needle) {
			t.Fatalf("expected patched generate.tf to contain %q, got:\n%s", needle, patched)
		}
	}

	// Second run is a no-op because fields are already present.
	again, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("second patchGeneratedConfig error: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("expected second run to apply nothing, got %v", again)
	}
}

func TestPatchGeneratedConfigIgnoresUndocumentedFields(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "apig_gateway.html.markdown"),
		[]byte("## Argument Reference\n* `zone_config` - (Required, Set) Zone config.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"),
		[]byte("resource \"alicloud_apig_gateway\" \"default\" {\n  zone_config {\n    select_option = \"Auto\"\n  }\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origGen := "resource \"alicloud_apig_gateway\" \"default-import\" {\n  payment_type = \"PayAsYouGo\"\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "generate.tf"), []byte(origGen), 0644); err != nil {
		t.Fatal(err)
	}

	applied, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("expected no overrides for undocumented field, got %v", applied)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if string(after) != origGen {
		t.Fatalf("generate.tf should remain untouched")
	}
}

func TestRealDocsDeclareApigGatewayAndPolicyOverrides(t *testing.T) {
	docsDir := filepath.Join("..", "..", "website", "docs", "r")
	gw := documentedManualImportFields(docsDir, "alicloud_apig_gateway")
	if len(gw) != 1 || gw[0] != "zone_config" {
		t.Fatalf("expected alicloud_apig_gateway override [zone_config], got %v", gw)
	}
	pol := documentedManualImportFields(docsDir, "alicloud_apig_policy")
	if len(pol) != 2 || pol[0] != "attach_resource_ids" || pol[1] != "attach_resource_type" {
		t.Fatalf("expected alicloud_apig_policy overrides [attach_resource_ids attach_resource_type], got %v", pol)
	}
}
