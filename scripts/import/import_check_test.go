package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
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
{"mode":"managed","type":"alicloud_oss_bucket_object","name":"code","instances":[{"attributes":{"id":"code.zip"}}]},
{"mode":"managed","type":"alicloud_cs_managed_kubernetes","name":"default","instances":[{"attributes":{"id":"cluster-id"}}]},
{"mode":"managed","type":"alicloud_rds_account","name":"example","instances":[{"attributes":{"id":"account-id"}}]}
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
	if !strings.Contains(string(got), "alicloud_ecs_snapshot_lock.example-import") || strings.Contains(string(got), "maxcompute") || strings.Contains(string(got), "oss_bucket_object") || strings.Contains(string(got), "cs_managed_kubernetes") || strings.Contains(string(got), "rds_account") {
		t.Fatalf("unexpected imports: %s", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "import-capabilities.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report ImportCapabilityReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, skip := range report.Skipped {
		if skip.Address == "alicloud_cs_managed_kubernetes.default" {
			found = true
			if !strings.Contains(skip.Reason, "name_prefix, new_nat_gateway and slb_internet_enabled are not restored by import") {
				t.Fatalf("unreasoned cluster skip: %+v", skip)
			}
		}
	}
	if !found {
		t.Fatalf("expected the ACK cluster import exception in the report: %+v", report)
	}
	accountSkipped := false
	for _, skip := range report.Skipped {
		if skip.Address == "alicloud_rds_account.example" {
			accountSkipped = true
			if !strings.Contains(skip.Reason, "sensitive ExactlyOneOf password group is not returned by the API") {
				t.Fatalf("unreasoned account skip: %+v", skip)
			}
		}
	}
	if !accountSkipped {
		t.Fatalf("expected the RDS account import exception in the report: %+v", report)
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

// The default binding must not emit an import provider argument: Terraform
// resolves it implicitly, and once -generate-config-out has written the
// imported resource blocks the import blocks no longer generate
// configuration, so the argument is rejected by the plan retry that runs
// after import-patch (the documented-manual-import recovery).
func TestDefaultBindingOmitsImportProviderArgument(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_test","name":"default","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":"root"}}]}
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
	if len(blocks) != 1 {
		t.Fatalf("expected one import: %s", got)
	}
	if attr := blocks[0].Body.Attributes["provider"]; attr != nil {
		t.Fatalf("default binding must not emit an import provider argument: %s", got)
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
	// alicloud_apig_policy declares the manual-import note on its attach
	// fields, but those fields are Optional here, so only Required fields
	// with the note are collected and policy resolves no overrides.
	pol := documentedManualImportFields(docsDir, "alicloud_apig_policy")
	if len(pol) != 0 {
		t.Fatalf("expected no alicloud_apig_policy overrides (attach fields are Optional), got %v", pol)
	}
}

// Terraform's -generate-config-out writes `attr = null # sensitive` for
// Required arguments the importer did not set, so the import plan fails with
// "Missing required argument" exactly like a missing attribute. The patch must
// restore such fields from main.tf and also drop the provider argument from
// import blocks whose targets generate.tf now defines, because Terraform only
// accepts that argument while the block generates configuration.
func TestUnitPatchGeneratedRestoresNullRequiredFields(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	doc := `## Argument Reference

* ` + "`secret_key`" + ` - (Required, Sensitive) The secret key. **Note: This parameter is not returned by the API and must be manually configured after import.**
`
	if err := os.WriteFile(filepath.Join(docsDir, "amqp_static_account.html.markdown"), []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}
	mainTf := `resource "alicloud_amqp_static_account" "default" {
  instance_id = "example-instance"
  access_key  = "LTAI-example"
  secret_key  = var.alicloud_test_accounts["owner"].secret_key
}
`
	generateTf := `resource "alicloud_amqp_static_account" "default-import" {
  access_key  = "LTAI-example"
  instance_id = "example-instance"
  secret_key  = null # sensitive
}
`
	importTf := `import {
  id = "example-instance:LTAI-example"
  to = alicloud_amqp_static_account.default-import
  provider = alicloud
}
`
	importMap := `{"alicloud_amqp_static_account.default-import": {"type": "alicloud_amqp_static_account", "name": "default"}}`
	for name, content := range map[string]string{
		"main.tf":         mainTf,
		"generate.tf":     generateTf,
		"import.tf":       importTf,
		importMapFilename: importMap,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	applied, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("patchGeneratedConfig error: %v", err)
	}
	if len(applied) != 1 || applied[0] != "alicloud_amqp_static_account.default-import.secret_key" {
		t.Fatalf("applied=%v, want [alicloud_amqp_static_account.default-import.secret_key]", applied)
	}

	patched, err := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, diags := hclsyntax.ParseConfig(patched, "generate.tf", hcl.InitialPos); diags.HasErrors() {
		t.Fatalf("patched generate.tf failed hclsyntax parse: %s\n%s", diags.Error(), patched)
	}
	for _, needle := range []string{
		`var.alicloud_test_accounts["owner"].secret_key`,
		`ignore_changes = [secret_key]`,
	} {
		if !strings.Contains(string(patched), needle) {
			t.Fatalf("expected patched generate.tf to contain %q, got:\n%s", needle, patched)
		}
	}
	if strings.Contains(string(patched), "= null") {
		t.Fatalf("expected the null literal to be replaced, got:\n%s", patched)
	}

	stripped, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, diags := hclsyntax.ParseConfig(stripped, "import.tf", hcl.InitialPos); diags.HasErrors() {
		t.Fatalf("patched import.tf failed hclsyntax parse: %s\n%s", diags.Error(), stripped)
	}
	if !strings.Contains(string(stripped), "to = alicloud_amqp_static_account.default-import") || strings.Contains(string(stripped), "provider") {
		t.Fatalf("expected import.tf to keep the target without the provider argument, got:\n%s", stripped)
	}

	// Second run is a no-op: the restored field is present and import.tf stays stripped.
	again, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("second patchGeneratedConfig error: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("expected second run to apply nothing, got %v", again)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "import.tf"))
	if string(after) != string(stripped) {
		t.Fatalf("second run rewrote import.tf:\n%s", after)
	}
}

// Only a bare null literal counts as absent; valued or unknown expressions
// (references, string literals) count as present and must be preserved.
func TestUnitHasFieldTreatsOnlyBareNullAsAbsent(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{`null`, false},
		{`null # sensitive`, false},
		{`var.alicloud_test_accounts["owner"].secret_key # sensitive`, true},
		{`alicloud_other.default.id`, true},
		{`"null"`, true},
		{`"literal"`, true},
	} {
		src := "resource \"alicloud_x\" \"y\" {\n  field = " + tc.expr + "\n}\n"
		file, diags := hclwrite.ParseConfig([]byte(src), "gen.tf", hcl.InitialPos)
		if diags.HasErrors() {
			t.Fatalf("parse %q: %s", tc.expr, diags.Error())
		}
		body := file.Body().Blocks()[0].Body()
		if got := hasField(body, "field"); got != tc.want {
			t.Fatalf("hasField(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}

func TestUnitPatchGeneratedPreservesValuedExpressions(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	doc := `## Argument Reference

* ` + "`secret_key`" + ` - (Required, Sensitive) The secret key. **Note: This parameter is not returned by the API and must be manually configured after import.**
`
	if err := os.WriteFile(filepath.Join(docsDir, "amqp_static_account.html.markdown"), []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}
	mainTf := `resource "alicloud_amqp_static_account" "valued" {
  instance_id = "example-instance"
  secret_key  = var.alicloud_test_accounts["owner"].secret_key
}

resource "alicloud_amqp_static_account" "missing" {
  instance_id = "other-instance"
  secret_key  = var.alicloud_test_accounts["owner"].secret_key
}
`
	// valued-import already carries a valued expression; missing-import
	// carries the null literal Terraform emits for unset Required arguments.
	generateTf := `resource "alicloud_amqp_static_account" "valued-import" {
  instance_id = "example-instance"
  secret_key  = var.alicloud_test_accounts["owner"].secret_key
}

resource "alicloud_amqp_static_account" "missing-import" {
  instance_id = "other-instance"
  secret_key  = null
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(mainTf), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "generate.tf"), []byte(generateTf), 0644); err != nil {
		t.Fatal(err)
	}

	applied, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("patchGeneratedConfig error: %v", err)
	}
	if len(applied) != 1 || applied[0] != "alicloud_amqp_static_account.missing-import.secret_key" {
		t.Fatalf("applied=%v, want [alicloud_amqp_static_account.missing-import.secret_key]", applied)
	}

	patched, err := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, diags := hclsyntax.ParseConfig(patched, "generate.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatalf("patched generate.tf failed hclsyntax parse: %s\n%s", diags.Error(), patched)
	}
	for _, block := range parsed.Body.(*hclsyntax.Body).Blocks {
		if block.Type != "resource" || len(block.Labels) != 2 {
			continue
		}
		hasLifecycle := false
		for _, child := range block.Body.Blocks {
			if child.Type == "lifecycle" {
				hasLifecycle = true
			}
		}
		if block.Labels[1] == "valued-import" {
			if hasLifecycle {
				t.Fatalf("valued expression must not gain ignore_changes, got:\n%s", patched)
			}
			if block.Body.Attributes["secret_key"] == nil {
				t.Fatalf("valued secret_key must stay present, got:\n%s", patched)
			}
		}
		if block.Labels[1] == "missing-import" && !hasLifecycle {
			t.Fatalf("restored null field must gain ignore_changes, got:\n%s", patched)
		}
	}
}

func TestUnitStripImportProviderArgs(t *testing.T) {
	dir := t.TempDir()
	generateTf := `resource "alicloud_amqp_static_account" "default-import" {
  access_key = "LTAI-example"
}

resource "alicloud_other" "pending-import" {
  name = "example"
}
`
	importTf := `import {
  id = "example-instance:LTAI-example"
  to = alicloud_amqp_static_account.default-import
  provider = alicloud
}

import {
  id = "other-instance:LTAI-other"
  to = alicloud_amqp_static_account.other-import
  provider = alicloud.owner
}

import {
  id = "other"
  to = alicloud_other.pending-import
  provider = alicloud.owner
}
`
	if err := os.WriteFile(filepath.Join(dir, "import.tf"), []byte(importTf), 0644); err != nil {
		t.Fatal(err)
	}
	genFile, diags := hclwrite.ParseConfig([]byte(generateTf), "generate.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatal(diags.Error())
	}

	if err := stripImportProviderArgs(dir, genFile); err != nil {
		t.Fatalf("stripImportProviderArgs error: %v", err)
	}

	stripped, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, diags := hclsyntax.ParseConfig(stripped, "import.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatalf("patched import.tf failed hclsyntax parse: %s\n%s", diags.Error(), stripped)
	}
	blocks := parsed.Body.(*hclsyntax.Body).Blocks
	if len(blocks) != 3 {
		t.Fatalf("expected three imports: %s", stripped)
	}
	// Root binding on a defined target: dropped, the default provider config binds identically.
	if blocks[0].Body.Attributes["provider"] != nil {
		t.Fatalf("expected root provider argument to be dropped: %s", stripped)
	}
	// Undefined target: the block still generates configuration, keep the provider argument.
	if blocks[1].Body.Attributes["provider"] == nil {
		t.Fatalf("expected provider argument kept for a still-generating import: %s", stripped)
	}
	// Alias binding on a defined target: moved onto the generated resource.
	if blocks[2].Body.Attributes["provider"] != nil {
		t.Fatalf("expected alias provider argument to be moved: %s", stripped)
	}
	genOut := string(hclwrite.Format(genFile.Bytes()))
	// Exactly one provider argument: the alias binding moved onto its
	// generated resource; the root-bound resource gains none.
	if strings.Count(genOut, "provider") != 1 || !strings.Contains(genOut, "provider = alicloud.owner") {
		t.Fatalf("expected only the moved alias binding in generate.tf, got:\n%s", genOut)
	}
}
