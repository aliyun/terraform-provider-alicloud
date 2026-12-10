package sdkv2

import (
	"os"
	"path/filepath"
	"testing"
)

// TestUnitGetModuleAddr covers malformed .terraform/modules/modules.json content:
// none of the cases below may panic or return anything other than the
// expected (empty or registry-derived) auxiliary string, because
// getModuleAddr runs on the provider configure path.
func TestUnitGetModuleAddr(t *testing.T) {
	testCases := []struct {
		name    string
		content string // modules.json content; unused when create is false
		create  bool   // whether the file is created at all
		want    string // expected getModuleAddr result
	}{
		{
			name:   "missing file",
			create: false,
			want:   "",
		},
		{
			name:    "empty file",
			create:  true,
			content: "",
			want:    "",
		},
		{
			name:    "truncated json",
			create:  true,
			content: `{"Modules": [{"Source": "registry.terraform.io/`,
			want:    "",
		},
		{
			name:    "empty object",
			create:  true,
			content: `{}`,
			want:    "",
		},
		{
			name:    "modules is an object not an array",
			create:  true,
			content: `{"Modules": {}}`,
			want:    "",
		},
		{
			name:    "modules is a string not an array",
			create:  true,
			content: `{"Modules": "terraform"}`,
			want:    "",
		},
		{
			name:    "null module element",
			create:  true,
			content: `{"Modules": [null]}`,
			want:    "",
		},
		{
			name:    "module element is a string not an object",
			create:  true,
			content: `{"Modules": ["terraform"]}`,
			want:    "",
		},
		{
			name:    "source is a number not a string",
			create:  true,
			content: `{"Modules": [{"Source": 123, "Version": "1.0.0"}]}`,
			want:    "",
		},
		{
			name:    "version is an array not a string",
			create:  true,
			content: `{"Modules": [{"Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": [1]}]}`,
			want:    "",
		},
		{
			name:    "non registry source",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "app.terraform.io/example/vpc/aws", "Version": "1.0.0"}]}`,
			want:    "",
		},
		{
			name:    "registry source without four segments",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc", "Version": "1.0.0"}]}`,
			want:    "",
		},
		{
			// A registry module without a Version field used to render the
			// literal "<nil>" via fmt.Sprint, then an empty "name/" entry with
			// typed decoding; records without a version are now skipped so no
			// unparseable UA entry is reported.
			name:    "registry module without version",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud"}]}`,
			want:    "",
		},
		{
			// A JSON null version decodes to the same zero-value string as a
			// missing field, so the record is skipped as well.
			name:    "registry module with null version",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": null}]}`,
			want:    "",
		},
		{
			// One record with a non-string Source must fail only its own
			// decode; the well-formed registry module is still reported.
			name:    "single bad record does not drop the good records",
			create:  true,
			content: `{"Modules": [{"Source": 123, "Version": "1.0.0"}, {"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0"}]}`,
			want:    " terraform-alicloud-vpc/1.11.0",
		},
		{
			// A null element decodes into a zero-value record and is skipped
			// without affecting the well-formed one.
			name:    "null element does not drop the good records",
			create:  true,
			content: `{"Modules": [null, {"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0"}]}`,
			want:    " terraform-alicloud-vpc/1.11.0",
		},
		{
			// A non-object element fails only its own decode, so the
			// well-formed registry module is still reported.
			name:    "string element does not drop the good records",
			create:  true,
			content: `{"Modules": ["terraform", {"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0"}]}`,
			want:    " terraform-alicloud-vpc/1.11.0",
		},
		{
			// A record whose version is missing is skipped while the record
			// with a valid version is still reported.
			name:    "record without version is skipped, versioned record kept",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud"}, {"Key": "rds", "Source": "registry.terraform.io/terraform-alicloud-modules/rds/alicloud", "Version": "1.2.0"}]}`,
			want:    " terraform-alicloud-rds/1.2.0",
		},
		{
			name:    "normal registry module",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0"}]}`,
			want:    " terraform-alicloud-vpc/1.11.0",
		},
		{
			name:    "mixed registry and non registry modules",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0"}, {"Key": "eks", "Source": "github.com/aliyun/terraform-elastic-alicloud-modules", "Version": "0.1.0"}, {"Key": "rds", "Source": "registry.terraform.io/terraform-alicloud-modules/rds/alicloud", "Version": "1.2.0"}]}`,
			want:    " terraform-alicloud-vpc/1.11.0 terraform-alicloud-rds/1.2.0",
		},
		{
			// Compatibility fixture: a manifest written by a real
			// Terraform/OpenTofu run carries Key and Dir on every record, and
			// a newer release may add root-level or record-level extension
			// fields that this read-only projection does not know.
			// encoding/json ignores unknown fields on decode, so the two
			// valid registry records are still reported with the unchanged
			// terraform-<name>-<module>/<version> form.
			name:    "key dir and unknown extension fields keep valid reporting",
			create:  true,
			content: `{"Modules": [{"Key": "vpc", "Source": "registry.terraform.io/terraform-alicloud-modules/vpc/alicloud", "Version": "1.11.0", "Dir": ".terraform/modules/vpc"}, {"Key": "rds", "Source": "registry.terraform.io/terraform-alicloud-modules/rds/alicloud", "Version": "1.2.0", "Dir": ".terraform/modules/rds", "UnknownRecordField": "future-extension"}], "UnknownRootField": {"Future": "extension"}}`,
			want:    " terraform-alicloud-vpc/1.11.0 terraform-alicloud-rds/1.2.0",
		},
		{
			// Compatibility fixture: a local working directory manifest mixes
			// the root module (empty Source), a local path module, and a
			// git-sourced module — none of which carry a Version — with a
			// normal versioned registry module. The versionless non-registry
			// records are skipped, the registry record is still reported, and
			// the auxiliary contribution cannot break configure.
			name:    "root local and git records without version mixed with registry record",
			create:  true,
			content: `{"Modules": [{"Key": "", "Source": "", "Dir": "."}, {"Key": "network", "Source": "./modules/network", "Dir": "modules/network"}, {"Key": "eks", "Source": "github.com/aliyun/terraform-elastic-alicloud-modules", "Dir": ".terraform/modules/eks"}, {"Key": "rds", "Source": "registry.terraform.io/terraform-alicloud-modules/rds/alicloud", "Version": "1.2.0", "Dir": ".terraform/modules/rds"}]}`,
			want:    " terraform-alicloud-rds/1.2.0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.create {
				modulesDir := filepath.Join(dir, ".terraform", "modules")
				if err := os.MkdirAll(modulesDir, 0755); err != nil {
					t.Fatalf("failed to create .terraform/modules: %v", err)
				}
				if err := os.WriteFile(filepath.Join(modulesDir, "modules.json"), []byte(tc.content), 0644); err != nil {
					t.Fatalf("failed to write modules.json: %v", err)
				}
			}
			t.Chdir(dir)

			if got := getModuleAddr(); got != tc.want {
				t.Errorf("getModuleAddr() = %q, want %q", got, tc.want)
			}
		})
	}
}
