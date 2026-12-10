package polardb_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdatasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAliCloudPolarDBSearchDataSource_basic(t *testing.T) {
	clusterId := polardbSearchAccClusterId(t)
	dbName := polardbSearchAccDbName()
	dataId := "data.alicloud_polardb_search.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBSearchDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudPolarDBSearchDataSourceBasic(clusterId, dbName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("id"), knownvalue.StringExact(clusterId)),
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("db_cluster_id"), knownvalue.StringExact(clusterId)),
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
				},
			},
			{
				// The AutoETL link list and version sections are read alongside the
				// status, so the data source query after a successful create covers
				// the read behavior of the whole Search contract.
				Config: testAccAliCloudPolarDBSearchDataSourceWithResource(clusterId, dbName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("db_name"), knownvalue.StringExact(dbName)),
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
				},
			},
			{
				// The link list filters are exercised together with the pagination
				// keys: type and status are the gateway enum values of the
				// DescribeSearchAutoETLLinks contract (the CloudSpec model maps
				// view/sql to the backend link types search/flink), and the page
				// keys echo the configured values back into the state.
				Config: testAccAliCloudPolarDBSearchDataSourceFiltered(clusterId, dbName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("page_number"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(dataId, tfjsonpath.New("page_size"), knownvalue.Int64Exact(10)),
				},
			},
		},
	})
}

// TestAccAliCloudPolarDBSearchDataSourceNotFound pins the target-missing
// semantics in an isolated test (precedent: the rds databases data source
// not-found case): the data source reads a literal cluster ID that cannot
// exist, and the status query's not-found verdict fails the read instead of
// answering an all-null result with a filled id. The query resolves during
// the plan phase and the step expects the failure, so the case carries no
// resource, no apply runs and no cleanup depends on it. The cluster env var
// is still required: the DescribeSearchAutoETLStatus call itself needs the
// Search API group product approval, and without it every failure mode
// collapses into an authorization error.
func TestAccAliCloudPolarDBSearchDataSourceNotFound(t *testing.T) {
	polardbSearchAccClusterId(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudPolarDBSearchDataSourceMissing(),
				// Pin the target-missing signal itself, not the shared wrapper
				// text: the read only reaches this verdict when the status
				// query fails with the cluster not-exist code the
				// searchNotFound contract matches.
				ExpectError: regexp.MustCompile(`InvalidDBClusterId\.NotFound`),
			},
		},
	})
}

// TestUnitAliCloudPolarDBSearchDataSourceSchema pins the data source contract:
// the type name, the single required key and one computed attribute for every
// read API of the CloudSpec Search model.
func TestUnitAliCloudPolarDBSearchDataSourceSchema(t *testing.T) {
	d := polardb.NewSearchDataSource()

	var metadata fwdatasource.MetadataResponse
	d.Metadata(context.Background(), fwdatasource.MetadataRequest{ProviderTypeName: "alicloud"}, &metadata)
	if metadata.TypeName != "alicloud_polardb_search" {
		t.Fatalf("TypeName = %q, want alicloud_polardb_search", metadata.TypeName)
	}

	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}

	attribute, ok := schemaResp.Schema.Attributes["db_cluster_id"].(fwdatasourceschema.StringAttribute)
	if !ok {
		t.Fatal("db_cluster_id attribute is missing or is not a string attribute")
	}
	if !attribute.Required || attribute.Computed || attribute.Optional {
		t.Fatalf("db_cluster_id must stay Required-only, got Required=%v Computed=%v Optional=%v", attribute.Required, attribute.Computed, attribute.Optional)
	}
	if _, ok := schemaResp.Schema.Attributes["id"]; !ok {
		t.Fatal("id attribute is missing")
	}
	for _, name := range []string{
		// DescribeSearchAutoETLStatus and DescribeSearchAutoETLLinks
		"enabled", "enabled_at", "current_cluster", "search_cluster", "flink_cluster", "gdn", "link_summary", "total_count", "auto_etl_links",
		// DescribeSearchAccessWhiteList
		"db_search_cluster_id", "locked", "group_items", "security_group_names",
		// DescribeSearchGlobalSecurityIPGroupRelation
		"global_security_ip_group_relations",
		// DescribeSearchUploadAccessStatus
		"upload_enabled", "upload_type", "bucket", "prefix", "oss_region", "has_scope", "scope", "scope_label", "scope_display_name", "scope_description", "plugin_scope", "resource_type", "resource_upload_prefix", "max_enabled_files", "authorized_user_ids",
		// DescribeSearchDictionaryFileList
		"dictionary_files",
		// DescribeSearchPluginList
		"plugins",
		// DescribeSearchVersion
		"engine", "db_version", "db_minor_version", "db_revision_version", "db_version_status", "db_version_type", "db_latest_version", "db_latest_stable_version", "is_latest_version",
	} {
		if _, ok := schemaResp.Schema.Attributes[name]; !ok {
			t.Errorf("attribute %q is missing from the data source schema", name)
		}
	}
	for _, name := range []string{"db_name", "type", "status", "white_list_type", "plugin_name", "dictionary_category", "file_names", "page_number", "page_size"} {
		if _, ok := schemaResp.Schema.Attributes[name]; !ok {
			t.Errorf("filter attribute %q is missing from the data source schema", name)
		}
	}
	// The list attributes must stay flat ListAttributes of ObjectType: the
	// provider is served through the protocol 5 muxed server, which rejects
	// nested attributes and fails the whole provider schema load.
	for _, name := range []string{"auto_etl_links", "group_items", "global_security_ip_group_relations", "dictionary_files", "plugins"} {
		list, ok := schemaResp.Schema.Attributes[name].(fwdatasourceschema.ListAttribute)
		if !ok {
			t.Errorf("attribute %q must be a flat list attribute, not a nested attribute", name)
			continue
		}
		if _, ok := list.ElementType.(types.ObjectType); !ok {
			t.Errorf("attribute %q must be a list of objects, got element type %T", name, list.ElementType)
		}
	}
}

func testAccAliCloudPolarDBSearchDataSourceBasic(clusterId, dbName string) string {
	return fmt.Sprintf(`
data "alicloud_polardb_search" "default" {
  db_cluster_id = "%s"
  db_name       = "%s"
}
`, clusterId, dbName)
}

func testAccAliCloudPolarDBSearchDataSourceWithResource(clusterId, dbName string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_search" "default" {
  db_cluster_id = "%s"
  db_name       = "%s"
}

data "alicloud_polardb_search" "default" {
  db_cluster_id = alicloud_polardb_search.default.db_cluster_id
  db_name       = alicloud_polardb_search.default.db_name
}
`, clusterId, dbName)
}

// testAccAliCloudPolarDBSearchDataSourceFiltered keeps the resource and adds
// the link list filters of the DescribeSearchAutoETLLinks contract to the
// query, so the filter parameters are exercised with real gateway values.
func testAccAliCloudPolarDBSearchDataSourceFiltered(clusterId, dbName string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_search" "default" {
  db_cluster_id = "%s"
  db_name       = "%s"
}

data "alicloud_polardb_search" "default" {
  db_cluster_id = alicloud_polardb_search.default.db_cluster_id
  db_name       = alicloud_polardb_search.default.db_name
  type          = "view"
  status        = "active"
  page_number   = 1
  page_size     = 10
}
`, clusterId, dbName)
}

// testAccAliCloudPolarDBSearchDataSourceMissing queries a cluster that cannot
// exist, pinning the target-missing semantics: the status query fails the read
// instead of returning an all-null result.
func testAccAliCloudPolarDBSearchDataSourceMissing() string {
	return `
data "alicloud_polardb_search" "default" {
  db_cluster_id = "pc-nonexistenttfaccsearch"
}
`
}
