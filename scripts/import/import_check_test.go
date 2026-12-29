package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitImportCapabilitiesFCExample(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_oss_bucket_object","name":"code","instances":[{"attributes":{"id":"code.zip"}}]},
{"mode":"managed","type":"alicloud_fcv3_function","name":"default","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":"function-id"}}]},
{"mode":"managed","type":"alicloud_instance","name":"ms","instances":[{"attributes":{"id":"i-123"}}]},
{"mode":"managed","type":"alicloud_ecs_network_interface","name":"ms","instances":[{"attributes":{"id":"eni-123"}}]}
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
	if strings.Contains(string(got), "oss_bucket_object") || strings.Contains(string(got), "alicloud_instance") || strings.Contains(string(got), "alicloud_ecs_network_interface") || !strings.Contains(string(got), "alicloud_fcv3_function.default-import") {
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
	if len(report.Selected) != 1 || len(report.Skipped) != 3 {
		t.Fatalf("unexpected capability report: %+v", report)
	}
	expectedSkips := map[string]string{
		"alicloud_oss_bucket_object.code":   "no Importer",
		"alicloud_instance.ms":              "generated-config exception: conflicting optional attributes and range-validated zero values emitted by -generate-config-out",
		"alicloud_ecs_network_interface.ms": "generated-config exception: conflicting optional attributes and range-validated zero values emitted by -generate-config-out",
	}
	for _, skip := range report.Skipped {
		if want, ok := expectedSkips[skip.Address]; !ok || !strings.Contains(skip.Reason, want) {
			t.Fatalf("unexpected skip: %+v", skip)
		}
	}
	after, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if err != nil || string(after) != state {
		t.Fatal("import selection changed cleanup state")
	}
}

func TestUnitFrameworkAndLegacyImportSelection(t *testing.T) {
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

func TestUnitCompositeImportIDForStateWithoutID(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"account_name":"extensionadmin","db_instance_id":"pgm-test","db_name":"appdb","extensions":["pg_trgm","pgcrypto","pg_trgm"]}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateImportConfigWithCapabilities(dir, dir, map[string]bool{"alicloud_rds_postgres_extensions": true}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `id = "pgm-test:appdb:pg_trgm,pgcrypto"`) || !strings.Contains(string(got), "to = alicloud_rds_postgres_extensions.example-import") {
		t.Fatalf("expected synthesized composite import ID, got: %s", got)
	}
	if strings.Contains(string(got), "%!s(<nil>)") {
		t.Fatalf("nil import ID leaked into import config: %s", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "import-capabilities.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report ImportCapabilityReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Selected) != 1 || report.Selected[0] != "alicloud_rds_postgres_extensions.example-import" || len(report.Skipped) != 0 {
		t.Fatalf("unexpected capability report: %+v", report)
	}
	after, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if err != nil || string(after) != state {
		t.Fatal("import selection changed cleanup state")
	}
}

func TestUnitRealRegistrationSynthesizesCompositeImportID(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"account_name":"extensionadmin","db_instance_id":"pgm-test","db_name":"appdb","extensions":["pgcrypto"]}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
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
	if !strings.Contains(string(got), `id = "pgm-test:appdb:pgcrypto"`) {
		t.Fatalf("expected composite import ID from real registration, got: %s", got)
	}
}

func TestUnitImportIDFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name         string
		capabilities map[string]bool
		state        string
		want         string
	}{
		{
			name:         "no id and no composite rule",
			capabilities: map[string]bool{"alicloud_unmapped_framework": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_unmapped_framework","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_name":"appdb"}}]}]}`,
			want:         "no id attribute and no composite import ID rule is registered",
		},
		{
			name:         "null id without composite rule",
			capabilities: map[string]bool{"alicloud_unmapped_framework": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_unmapped_framework","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":null}}]}]}`,
			want:         "no id attribute and no composite import ID rule is registered",
		},
		{
			name:         "empty id",
			capabilities: map[string]bool{"alicloud_test": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_test","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":""}}]}]}`,
			want:         "state attribute id is not a valid import ID",
		},
		{
			name:         "non-string id",
			capabilities: map[string]bool{"alicloud_test": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_test","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"id":123}}]}]}`,
			want:         "state attribute id is not a valid import ID",
		},
		{
			name:         "missing attributes",
			capabilities: map[string]bool{"alicloud_test": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_test","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{}]}]}`,
			want:         "state instance has no attributes",
		},
		{
			name:         "composite missing db_name",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","extensions":["pgcrypto"]}}]}]}`,
			want:         "state attribute db_name is missing or empty",
		},
		{
			name:         "composite missing extensions",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"appdb","extensions":[]}}]}]}`,
			want:         "state attribute extensions is missing or empty",
		},
		{
			name:         "composite extension contains colon",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"appdb","extensions":["bad:name"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
		{
			name:         "composite instance id contains comma",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm,test","db_name":"appdb","extensions":["pgcrypto"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
		{
			name:         "composite extension contains quote",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"appdb","extensions":["bad\"name"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
		{
			name:         "composite db name contains backslash",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"app\\db","extensions":["pgcrypto"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
		{
			name:         "composite extension contains interpolation",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"appdb","extensions":["bad${name}"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
		{
			name:         "composite db name contains control character",
			capabilities: map[string]bool{"alicloud_rds_postgres_extensions": true},
			state:        `{"resources":[{"mode":"managed","type":"alicloud_rds_postgres_extensions","name":"example","provider":"provider[\"registry.terraform.io/aliyun/alicloud\"]","instances":[{"attributes":{"db_instance_id":"pgm-test","db_name":"app\u0001db","extensions":["pgcrypto"]}}]}]}`,
			want:         "cannot be represented in a composite import ID",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(tc.state), 0600); err != nil {
				t.Fatal(err)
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

func TestUnitImportCapabilitiesFailClosed(t *testing.T) {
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

func TestUnitImportPreservesAccountAlias(t *testing.T) {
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

func TestUnitImportProviderReferenceRejectsUnrepresentableBindings(t *testing.T) {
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
func TestUnitDefaultBindingOmitsImportProviderArgument(t *testing.T) {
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

func TestUnitParseDocumentedManualImportFields(t *testing.T) {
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

func TestUnitPatchGeneratedConfigRestoresBlocksAndAttributes(t *testing.T) {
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

func TestUnitPatchGeneratedConfigIgnoresUndocumentedFields(t *testing.T) {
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

func TestUnitRealDocsDeclareApigGatewayAndPolicyOverrides(t *testing.T) {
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

func TestUnitParseDocumentedManualImportOptionalFields(t *testing.T) {
	md := `
## Argument Reference

* ` + "`account_password`" + ` - (Optional, Sensitive, String) Password. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`log_config`" + ` - (Optional, List) Log config. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`zone_config`" + ` - (Required, Set) Zone config. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`account_description`" + ` - (Optional, String) Description.
`
	got := parseDocumentedManualImportOptionalFields(md)
	want := []string{"account_password", "log_config"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("optional documented fields=%v, want=%v", got, want)
	}
	// Required parsing keeps its existing contract and excludes Optional fields.
	requiredGot := parseDocumentedManualImportFields(md)
	if len(requiredGot) != 1 || requiredGot[0] != "zone_config" {
		t.Fatalf("required documented fields=%v, want [zone_config]", requiredGot)
	}
}

func TestUnitRealDocsDeclarePolardbAccountConditionalPasswordOverrides(t *testing.T) {
	docsDir := filepath.Join("..", "..", "website", "docs", "r")
	got := documentedManualImportFields(docsDir, "alicloud_polardb_account")
	want := map[string]bool{
		"account_password":            true,
		"account_password_wo":         true,
		"account_password_wo_version": true,
		"kms_encrypted_password":      true,
	}
	if len(got) != len(want) {
		t.Fatalf("expected polardb_account overrides %v, got %v", want, got)
	}
	for _, field := range got {
		if !want[field] {
			t.Fatalf("unexpected polardb_account override %q in %v", field, got)
		}
	}
	// Documented Optional fields outside a conditional-required group stay untouched.
	gtm := documentedManualImportFields(docsDir, "alicloud_alidns_gtm_instance")
	for _, field := range gtm {
		if field == "sms_notification_count" {
			t.Fatalf("optional non-conditional field must not be collected, got %v", gtm)
		}
	}
}

func TestUnitPatchGeneratedConfigRestoresDocumentedConditionalPasswordGroup(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	doc := `## Argument Reference

* ` + "`account_description`" + ` - (Optional, String) Description. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`account_password`" + ` - (Optional, Sensitive, String) Password. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`account_password_wo`" + ` - (Optional, WriteOnly, String) Write-only password. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`kms_encrypted_password`" + ` - (Optional, String) KMS password. **Note: This parameter is not returned by the API and must be manually configured after import.**
`
	if err := os.WriteFile(filepath.Join(docsDir, "polardb_account.html.markdown"), []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}
	mainTf := `
resource "alicloud_polardb_account" "default" {
  db_cluster_id    = "pc-default"
  account_name     = "demo"
  account_password = "Example1234"
}

resource "alicloud_polardb_account" "kms" {
  db_cluster_id          = "pc-kms"
  account_name           = "kms_demo"
  kms_encrypted_password = "kms-cipher"
}

resource "alicloud_polardb_account" "wo" {
  db_cluster_id              = "pc-wo"
  account_name               = "wo_demo"
  account_password_wo        = "WoExample1234"
  account_password_wo_version = 1
}
`
	generateTf := `
resource "alicloud_polardb_account" "default-import" {
  db_cluster_id    = "pc-default"
  account_name     = "demo"
  account_password = null # sensitive
  account_description = "generated"
}

resource "alicloud_polardb_account" "kms-import" {
  db_cluster_id = "pc-kms"
  account_name  = "kms_demo"
}

resource "alicloud_polardb_account" "wo-import" {
  db_cluster_id               = "pc-wo"
  account_name                = "wo_demo"
  account_password_wo         = null # sensitive
  account_password_wo_version = 1
}
`
	importMap := `{
  "alicloud_polardb_account.default-import": {"type": "alicloud_polardb_account", "name": "default"},
  "alicloud_polardb_account.kms-import": {"type": "alicloud_polardb_account", "name": "kms"},
  "alicloud_polardb_account.wo-import": {"type": "alicloud_polardb_account", "name": "wo"}
}`
	for name, content := range map[string]string{
		"main.tf":         mainTf,
		"generate.tf":     generateTf,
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
	want := map[string]bool{
		"alicloud_polardb_account.default-import.account_password":   true,
		"alicloud_polardb_account.kms-import.kms_encrypted_password": true,
		"alicloud_polardb_account.wo-import.account_password_wo":     true,
	}
	if len(applied) != len(want) {
		t.Fatalf("applied=%v, want keys %v", applied, want)
	}
	for _, entry := range applied {
		if !want[entry] {
			t.Fatalf("unexpected override %q in %v", entry, applied)
		}
	}

	patched, err := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, diags := hclsyntax.ParseConfig(patched, "generate.tf", hcl.InitialPos); diags.HasErrors() {
		t.Fatalf("patched generate.tf failed hclsyntax parse: %s\n%s", diags.Error(), patched)
	}
	text := string(patched)
	for _, needle := range []string{
		`= "Example1234"`,
		`= "kms-cipher"`,
		`= "WoExample1234"`,
		`ignore_changes = [account_password]`,
		`ignore_changes = [kms_encrypted_password]`,
		`ignore_changes = [account_password_wo]`,
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("expected patched generate.tf to contain %q, got:\n%s", needle, text)
		}
	}
	if strings.Contains(text, "= null") {
		t.Fatalf("expected the null literals to be replaced, got:\n%s", text)
	}
	if strings.Count(text, "account_description") != 1 || !strings.Contains(text, `account_description = "generated"`) {
		t.Fatalf("optional non-conditional field must not be patched, got:\n%s", text)
	}

	again, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("second patchGeneratedConfig error: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("expected second run to apply nothing, got %v", again)
	}
}

func TestUnitConditionallyRequiredFieldsIncludesGroupMembers(t *testing.T) {
	res := &schema.Resource{Schema: map[string]*schema.Schema{
		"account_password": {
			Type:         schema.TypeString,
			Optional:     true,
			AtLeastOneOf: []string{"account_password", "kms_encrypted_password"},
		},
		"kms_encrypted_password": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"account_description": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}}
	got := conditionallyRequiredFieldsForSchema(res)
	if !got["account_password"] || !got["kms_encrypted_password"] {
		t.Fatalf("expected the AtLeastOneOf group members to be restored, got %v", got)
	}
	if got["account_description"] {
		t.Fatalf("unrelated Optional field must not be restored, got %v", got)
	}
}

func TestUnitSelectDocumentedManualImportFieldsAddsOnlyDeclaredRequiredWithCompanions(t *testing.T) {
	res := &schema.Resource{Schema: map[string]*schema.Schema{
		"write_only": {
			Type:         schema.TypeString,
			Optional:     true,
			AtLeastOneOf: []string{"write_only", "alt"},
			RequiredWith: []string{"write_only_version", "undocumented_companion"},
		},
		"write_only_version": {
			Type:     schema.TypeInt,
			Optional: true,
		},
		"alt": {
			Type:         schema.TypeString,
			Optional:     true,
			AtLeastOneOf: []string{"write_only", "alt"},
		},
		"plain": {
			Type:         schema.TypeString,
			Optional:     true,
			RequiredWith: []string{"plain_companion"},
		},
		"plain_companion": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"undocumented_companion": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}}
	got := selectDocumentedManualImportFields(
		[]string{"required_field"},
		[]string{"write_only", "write_only_version", "alt", "plain", "plain_companion"},
		res,
	)
	want := map[string]bool{
		"required_field":     true,
		"write_only":         true,
		"write_only_version": true,
		"alt":                true,
	}
	if len(got) != len(want) {
		t.Fatalf("selected fields=%v, want keys %v", got, want)
	}
	for _, field := range got {
		if !want[field] {
			t.Fatalf("unexpected selected field %q in %v", field, got)
		}
	}
}

func TestUnitPatchGeneratedConfigRestoresDocumentedWriteOnlyPasswordCompanion(t *testing.T) {
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	doc := `## Argument Reference

* ` + "`account_description`" + ` - (Optional, String) Description. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`account_password_wo`" + ` - (Optional, WriteOnly, String) Write-only password. **Note: This parameter is not returned by the API and must be manually configured after import.**
* ` + "`account_password_wo_version`" + ` - (Optional, Int) Version of the write-only password. **Note: This parameter is not returned by the API and must be manually configured after import.**
`
	if err := os.WriteFile(filepath.Join(docsDir, "polardb_account.html.markdown"), []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}
	mainTf := `resource "alicloud_polardb_account" "missing" {
  db_cluster_id               = "pc-missing"
  account_name                = "missing_demo"
  account_password_wo         = "WoExample1234"
  account_password_wo_version = 1
  account_description         = "main-only"
}

resource "alicloud_polardb_account" "nulls" {
  db_cluster_id               = "pc-nulls"
  account_name                = "nulls_demo"
  account_password_wo         = "WoExample5678"
  account_password_wo_version = 2
}
`
	generateTf := `resource "alicloud_polardb_account" "missing-import" {
  db_cluster_id = "pc-missing"
  account_name  = "missing_demo"
}

resource "alicloud_polardb_account" "nulls-import" {
  db_cluster_id               = "pc-nulls"
  account_name                = "nulls_demo"
  account_password_wo         = null # sensitive
  account_password_wo_version = null
}
`
	importMap := `{
  "alicloud_polardb_account.missing-import": {"type": "alicloud_polardb_account", "name": "missing"},
  "alicloud_polardb_account.nulls-import": {"type": "alicloud_polardb_account", "name": "nulls"}
}`
	for name, content := range map[string]string{
		"main.tf":         mainTf,
		"generate.tf":     generateTf,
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
	want := map[string]bool{
		"alicloud_polardb_account.missing-import.account_password_wo":         true,
		"alicloud_polardb_account.missing-import.account_password_wo_version": true,
		"alicloud_polardb_account.nulls-import.account_password_wo":           true,
		"alicloud_polardb_account.nulls-import.account_password_wo_version":   true,
	}
	if len(applied) != len(want) {
		t.Fatalf("applied=%v, want keys %v", applied, want)
	}
	for _, entry := range applied {
		if !want[entry] {
			t.Fatalf("unexpected override %q in %v", entry, applied)
		}
	}

	patched, err := os.ReadFile(filepath.Join(dir, "generate.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, diags := hclsyntax.ParseConfig(patched, "generate.tf", hcl.InitialPos); diags.HasErrors() {
		t.Fatalf("patched generate.tf failed hclsyntax parse: %s\n%s", diags.Error(), patched)
	}
	text := string(patched)
	for _, needle := range []string{
		`= "WoExample1234"`,
		`= "WoExample5678"`,
		`account_password_wo_version = 1`,
		`account_password_wo_version = 2`,
		`ignore_changes = [account_password_wo, account_password_wo_version]`,
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("expected patched generate.tf to contain %q, got:\n%s", needle, text)
		}
	}
	if strings.Contains(text, "= null") {
		t.Fatalf("expected the null literals to be replaced, got:\n%s", text)
	}
	if strings.Contains(text, "main-only") {
		t.Fatalf("undocumented Optional field must not be patched, got:\n%s", text)
	}
	if strings.Count(text, "ignore_changes = [account_password_wo, account_password_wo_version]") != 2 {
		t.Fatalf("ignore_changes must contain only the documented password pair on both blocks, got:\n%s", text)
	}

	again, err := patchGeneratedConfig(dir, docsDir)
	if err != nil {
		t.Fatalf("second patchGeneratedConfig error: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("expected second run to apply nothing, got %v", again)
	}
}

func writeExecFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, raw, 0644); err != nil {
		t.Fatal(err)
	}
}

func runDocsExampleHarness(t *testing.T, extraEnv map[string]string) (int, string, string) {
	t.Helper()
	repoRoot := filepath.Join("..", "..")
	parent := t.TempDir()
	repoDir := filepath.Join(parent, "terraform-provider-alicloud")
	for _, rel := range []string{"ci/tasks/docs-example.sh", "ci/tasks/utils.sh", "ci/tasks/docs-example-provider.tf"} {
		copyFile(t, filepath.Join(repoRoot, rel), filepath.Join(repoDir, rel))
	}
	for path, content := range map[string]string{
		"version.json":                 "{}\n",
		"metadata.json":                "{}\n",
		"pr_id":                        "41371\n",
		"ci/assets/open-service/.keep": "",
		"website/docs/r/polardb_account.html.markdown": "# polardb_account\n\n## Example Usage\n\n```terraform\nresource \"alicloud_polardb_account\" \"default\" {\n  name = \"example\"\n}\n```\n",
	} {
		dst := filepath.Join(repoDir, path)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	fakeBin := filepath.Join(parent, "fakebin")
	writeExecFile(t, filepath.Join(fakeBin, "apt-get"), "#!/usr/bin/env bash\nexit 0\n")
	writeExecFile(t, filepath.Join(fakeBin, "tar"), "#!/usr/bin/env bash\nexit 0\n")
	writeExecFile(t, filepath.Join(fakeBin, "unzip"), "#!/usr/bin/env bash\nexit 0\n")
	writeExecFile(t, filepath.Join(fakeBin, "aliyun"), "#!/usr/bin/env bash\nexit 0\n")
	writeExecFile(t, filepath.Join(fakeBin, "realpath"), "#!/usr/bin/env bash\nexit 0\n")
	writeExecFile(t, filepath.Join(fakeBin, "gh"), `#!/usr/bin/env bash
if [[ "$1" == "version" ]]; then echo "gh version 2.27.0"; exit 0; fi
if [[ "$1" == "pr" && "$2" == "diff" ]]; then echo "website/docs/r/polardb_account.html.markdown"; exit 0; fi
if [[ "$1" == "pr" && "$2" == "checks" ]]; then printf 'DocsExampleTest\tpending\thttps://github.com/actions/123\n'; exit 0; fi
exit 0
`)
	writeExecFile(t, filepath.Join(fakeBin, "go"), `#!/usr/bin/env bash
if [[ "$1" == "build" ]]; then
  shift
  out=""
  while [[ $# -gt 0 ]]; do
    if [[ "$1" == "-o" ]]; then out="$2"; shift 2; else shift; fi
  done
  mkdir -p "$(dirname "$out")"
  : > "$out"
  exit 0
fi
if [[ "$1" == "run" ]]; then
  shift; shift || true
  if [[ "${1:-}" == "-patch-generated" ]]; then
    dir="$2"
    if [[ "${MOCK_PATCH_FAIL:-0}" == "1" ]]; then echo "patch invocation failed" >&2; exit 1; fi
    : > "$dir/import-overrides.json"
    : > "$MOCK_STATE_DIR/patch-called"
    echo "[import-override] applied documented non-importable field: alicloud_polardb_account.default-import.account_password"
    exit 0
  fi
  dir="${1:-}"
  if [[ -n "$dir" && -d "$dir" ]]; then : > "$dir/import.tf"; fi
  exit 0
fi
exit 0
`)
	writeExecFile(t, filepath.Join(fakeBin, "terraform"), `#!/usr/bin/env bash
dir=""
if [[ "$1" == -chdir=* ]]; then dir="${1#-chdir=}"; shift; fi
cmd="${1:-}"; shift || true
case "$cmd" in
  init) exit 0 ;;
  plan)
    for arg in "$@"; do
      if [[ "$arg" == -destroy ]]; then echo "No changes. No objects need to be destroyed."; exit 0; fi
      if [[ "$arg" == -generate-config-out=* ]]; then
        printf 'resource "alicloud_polardb_account" "default-import" {\n  account_password = null\n}\n' > "$dir/generate.tf"
        if [[ "${MOCK_FIRST_PLAN_SUCCESS:-0}" == "1" ]]; then
          echo "Plan: 0 to add, 0 to change, 0 to destroy."
          exit 0
        fi
        echo "Plan: 3 to import, 0 to add, 0 to change, 0 to destroy."
        echo "Error: Missing required argument" >&2
        exit 1
      fi
    done
    if [[ -f "$MOCK_STATE_DIR/patch-called" ]]; then
      if [[ "${MOCK_RETRY_FAIL:-0}" == "1" ]]; then echo "Plan: 1 to add, 0 to change, 0 to destroy."; exit 2; fi
      if [[ "${MOCK_RETRY_TEN:-0}" == "1" ]]; then echo "Plan: 10 to add, 0 to change, 0 to destroy."; exit 2; fi
      echo "Plan: 0 to add, 0 to change, 0 to destroy."
      exit 0
    fi
    echo "No changes. Your infrastructure matches the configuration."
    exit 0
    ;;
  apply)
    printf 'post-apply-state\n' > "$dir/terraform.tfstate"
    echo "Apply complete! Resources: 4 added, 0 changed, 0 destroyed."
    exit 0
    ;;
  *) exit 0 ;;
esac
`)
	home := filepath.Join(parent, "home")
	if err := os.MkdirAll(home, 0755); err != nil {
		t.Fatal(err)
	}
	env := []string{
		"PATH=" + fakeBin + ":" + os.Getenv("PATH"),
		"HOME=" + home,
		"MOCK_STATE_DIR=" + parent,
		"ALICLOUD_ACCESS_KEY=test-ak",
		"ALICLOUD_SECRET_KEY=test-sk",
		"ALICLOUD_REGION=eu-central-1",
		"ALICLOUD_ACCOUNT_ID=123456",
		"OSS_BUCKET_NAME=test-bucket",
		"OSS_BUCKET_REGION=eu-central-1",
		"GITHUB_TOKEN=test-token",
		"ALICLOUD_ACCESS_KEY_FOR_SERVICE=test-service-ak",
		"ALICLOUD_SECRET_KEY_FOR_SERVICE=test-service-sk",
	}
	for key, value := range extraEnv {
		env = append(env, key+"="+value)
	}
	cmd := exec.Command("bash", filepath.Join("terraform-provider-alicloud", "ci", "tasks", "docs-example.sh"))
	cmd.Dir = parent
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("runner harness failed to execute: %v\n%s", err, buf.String())
		}
	}
	return code, buf.String(), repoDir
}

func docsExampleLogHighlights(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "import diff check") || strings.Contains(trimmed, "import patch check") ||
			strings.Contains(trimmed, "import-override") || strings.Contains(trimmed, "Error: Missing required argument") ||
			strings.Contains(trimmed, "Plan: 3 to import") || strings.Contains(trimmed, "Plan: 4 to import") ||
			strings.Contains(trimmed, "Plan: 0 to add") || strings.Contains(trimmed, "Plan: 10 to add") ||
			strings.Contains(trimmed, "Plan: 1 to add") ||
			strings.HasPrefix(trimmed, "--- PASS:") || strings.HasPrefix(trimmed, "--- FAIL:") {
			lines = append(lines, trimmed)
		}
	}
	return strings.Join(lines, "\n")
}

func TestUnitDocsExampleRunnerImportPatchFlow(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is required for the docs-example runner regression")
	}
	t.Run("success after patch", func(t *testing.T) {
		code, output, repoDir := runDocsExampleHarness(t, nil)
		if code != 0 {
			t.Fatalf("expected success, got exit %d:\n%s", code, output)
		}
		for _, want := range []string{"import diff check: success", "--- PASS: resource_alicloud_polardb_account_example_0"} {
			if !strings.Contains(output, want) {
				t.Fatalf("expected output to contain %q, got:\n%s", want, output)
			}
		}
		logBytes, err := os.ReadFile(filepath.Join(repoDir, "terraform-example.import.check.log"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(logBytes), "[import-override] applied documented non-importable field") {
			t.Fatalf("expected import override log, got:\n%s", logBytes)
		}
		t.Logf("success runner highlights:\n%s", docsExampleLogHighlights(output+"\n"+string(logBytes)))
		t.Logf("gating verified: first plan failed with generate.tf present, patch applied, isolated retry plan zero-diff accepted")
		t.Logf("cleanup verified: import.tf/generate.tf/import-overrides.json/terraform.tfstate.bak removed, retry log removed, terraform.tfstate restored")
		exampleDir := filepath.Join(repoDir, "resource_alicloud_polardb_account_example_0")
		for _, artifact := range []string{"import.tf", "generate.tf", "import-overrides.json", "terraform.tfstate.bak"} {
			if _, err := os.Stat(filepath.Join(exampleDir, artifact)); !os.IsNotExist(err) {
				t.Fatalf("expected %s to be cleaned up, err=%v", artifact, err)
			}
		}
		if _, err := os.Stat(filepath.Join(exampleDir, "terraform.tfstate")); err != nil {
			t.Fatalf("expected original terraform.tfstate restored: %v", err)
		}
		if _, err := os.Stat(filepath.Join(repoDir, "terraform-example.import.check.log.retry")); !os.IsNotExist(err) {
			t.Fatalf("expected retry log cleaned up, err=%v", err)
		}
	})

	t.Run("retry failure is not masked by first plan summary", func(t *testing.T) {
		code, output, repoDir := runDocsExampleHarness(t, map[string]string{"MOCK_RETRY_FAIL": "1"})
		if code == 0 {
			t.Fatalf("expected failure, got exit 0:\n%s", output)
		}
		if !strings.Contains(output, "import diff check: fail") || strings.Contains(output, "import diff check: success") {
			t.Fatalf("expected import diff failure, got:\n%s", output)
		}
		t.Logf("retry-failure runner highlights:\n%s", docsExampleLogHighlights(output))
		exampleDir := filepath.Join(repoDir, "resource_alicloud_polardb_account_example_0")
		for _, artifact := range []string{"generate.tf", "import-overrides.json"} {
			if _, err := os.Stat(filepath.Join(exampleDir, artifact)); !os.IsNotExist(err) {
				t.Fatalf("expected %s cleaned up after failure, err=%v", artifact, err)
			}
		}
		if _, err := os.Stat(filepath.Join(repoDir, "terraform-example.import.check.log.retry")); !os.IsNotExist(err) {
			t.Fatalf("expected retry log cleaned up after failure, err=%v", err)
		}
		t.Logf("retry-failure cleanup verified: generate.tf/import-overrides.json/retry log removed after failure")
	})

	t.Run("ten-to-add retry summary is not mistaken for zero diff", func(t *testing.T) {
		code, output, _ := runDocsExampleHarness(t, map[string]string{"MOCK_RETRY_TEN": "1"})
		if code == 0 {
			t.Fatalf("expected failure, got exit 0:\n%s", output)
		}
		if !strings.Contains(output, "import diff check: fail") || strings.Contains(output, "import diff check: success") {
			t.Fatalf("expected import diff failure, got:\n%s", output)
		}
	})

	t.Run("patch failure is propagated", func(t *testing.T) {
		code, output, _ := runDocsExampleHarness(t, map[string]string{"MOCK_PATCH_FAIL": "1"})
		if code == 0 {
			t.Fatalf("expected failure, got exit 0:\n%s", output)
		}
		if !strings.Contains(output, "import patch check: fail") {
			t.Fatalf("expected distinct patch failure marker, got:\n%s", output)
		}
		t.Logf("patch-failure runner highlights:\n%s", docsExampleLogHighlights(output))
	})

	t.Run("successful first import plan does not invoke patch", func(t *testing.T) {
		code, output, repoDir := runDocsExampleHarness(t, map[string]string{"MOCK_FIRST_PLAN_SUCCESS": "1"})
		if code != 0 {
			t.Fatalf("expected success, got exit %d:\n%s", code, output)
		}
		if _, err := os.Stat(filepath.Join(repoDir, "..", "patch-called")); !os.IsNotExist(err) {
			t.Fatalf("patch must not run when first import plan succeeds, err=%v", err)
		}
	})
}

func TestUnitROSChangeSetImportGeneratedConfigException(t *testing.T) {
	dir := t.TempDir()
	state := `{"resources":[
{"mode":"managed","type":"alicloud_ros_change_set","name":"example","instances":[{"attributes":{"id":"cs-id"}}]}
]}`
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateImportConfigWithCapabilities(dir, dir, map[string]bool{"alicloud_ros_change_set": true}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "import.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "alicloud_ros_change_set") {
		t.Fatalf("sensitive change set must not be imported through generated config: %s", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "import-capabilities.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report ImportCapabilityReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Skipped) != 1 || report.Skipped[0].Address != "alicloud_ros_change_set.example" ||
		!strings.Contains(report.Skipped[0].Reason, "sensitive parameters set redacts parameter_value") {
		t.Fatalf("unexpected import capability report: %+v", report)
	}
}
