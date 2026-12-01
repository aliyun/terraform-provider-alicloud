package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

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
