package cs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cs"
	"github.com/hashicorp/terraform-plugin-framework/list"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestUnitCSKubernetesAddonListRegistration(t *testing.T) {
	var declarationFound bool
	for _, declaration := range cs.ServicePackage().ListResources {
		if declaration.TypeName != "alicloud_cs_kubernetes_addon" {
			continue
		}
		declarationFound = true
		listResource := declaration.Factory()
		var resp fwresource.MetadataResponse
		listResource.Metadata(context.Background(), fwresource.MetadataRequest{}, &resp)
		if resp.TypeName != "alicloud_cs_kubernetes_addon" {
			t.Fatalf("unexpected list type name %q", resp.TypeName)
		}
		schemaResp := list.ListResourceSchemaResponse{}
		listResource.ListResourceConfigSchema(context.Background(), list.ListResourceSchemaRequest{}, &schemaResp)
		clusterID, ok := schemaResp.Schema.Attributes["cluster_id"]
		if !ok || !clusterID.IsRequired() {
			t.Fatal("cluster_id must be required")
		}
		nameRegex, ok := schemaResp.Schema.Attributes["name_regex"]
		if !ok || !nameRegex.IsOptional() {
			t.Fatal("name_regex must be optional")
		}
	}
	if !declarationFound {
		t.Fatal("expected alicloud_cs_kubernetes_addon list registration")
	}
}

func TestAccAliCloudCSKubernetesAddon_listBasic(t *testing.T) {
	name := fmt.Sprintf("tf-testAccCSAddonList-%d", tfacctest.RandIntRange(1000000, 9999999))
	clusterID := ""
	setClusterID := func() {
		if clusterID == "" {
			t.Fatal("expected the cluster ID captured from the first test step")
		}
		if err := os.Setenv("TF_VAR_cluster_id", clusterID); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = os.Unsetenv("TF_VAR_cluster_id") })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: dataSourceCSAddonsConfigDependence(name),
				Check: resource.TestCheckResourceAttrWith("alicloud_cs_managed_kubernetes.default.0", "id", func(value string) error {
					clusterID = value
					return nil
				}),
			},
			{
				PreConfig: setClusterID,
				Query:     true,
				Config:    testAccCSKubernetesAddonListConfig("^metrics-server$", false),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("alicloud_cs_kubernetes_addon.test", 1),
					querycheck.ExpectIdentity("alicloud_cs_kubernetes_addon.test", map[string]knownvalue.Check{
						"cluster_id": knownvalue.NotNull(),
						"name":       knownvalue.StringExact("metrics-server"),
					}),
				},
			},
			{
				PreConfig: setClusterID,
				Query:     true,
				Config:    testAccCSKubernetesAddonListConfig("^migrate-controller$", false),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("alicloud_cs_kubernetes_addon.test", 0),
				},
			},
			{
				PreConfig: setClusterID,
				Query:     true,
				Config:    testAccCSKubernetesAddonListConfig("^metrics-server$", true),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("alicloud_cs_kubernetes_addon.test", 1),
					querycheck.ExpectResourceKnownValues("alicloud_cs_kubernetes_addon.test", queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
						"cluster_id": knownvalue.NotNull(),
						"name":       knownvalue.StringExact("metrics-server"),
					}), []querycheck.KnownValueCheck{
						{Path: tfjsonpath.New("cluster_id"), KnownValue: knownvalue.NotNull()},
						{Path: tfjsonpath.New("name"), KnownValue: knownvalue.StringExact("metrics-server")},
						{Path: tfjsonpath.New("version"), KnownValue: knownvalue.NotNull()},
						{Path: tfjsonpath.New("config"), KnownValue: knownvalue.StringFunc(func(value string) error {
							var config map[string]interface{}
							if err := json.Unmarshal([]byte(value), &config); err != nil {
								return err
							}
							if got := config["MemoryRequest"]; got != "500Mi" {
								return fmt.Errorf("expected remote MemoryRequest to be preserved, got %#v", got)
							}
							return nil
						})},
					}),
				},
			},
		},
	})
}

func testAccCSKubernetesAddonListConfig(nameRegex string, includeResource bool) string {
	return fmt.Sprintf(`
variable "cluster_id" {
  type = string
}

provider "alicloud" {}

list "alicloud_cs_kubernetes_addon" "test" {
  provider = alicloud

  include_resource = %t

  config {
    cluster_id = var.cluster_id
    name_regex = %q
  }
}
`, includeResource, nameRegex)
}
