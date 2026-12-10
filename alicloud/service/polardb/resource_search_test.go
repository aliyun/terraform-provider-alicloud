package polardb_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwresourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The Search APIs of polardb 2017-08-01 are still Private in the API gateway
// and run only after the per-group product approval recorded on the source
// workitem. The acceptance tests therefore target a cluster that already has
// the Search engine attached, read from ALICLOUD_POLARDB_SEARCH_CLUSTER_ID,
// and every Private-API failure is recorded verbatim instead of being treated
// as a pass.
const (
	polardbSearchClusterIdEnv = "ALICLOUD_POLARDB_SEARCH_CLUSTER_ID"
	polardbSearchDbNameEnv    = "ALICLOUD_POLARDB_SEARCH_DB_NAME"
)

// polardbSearchAccClusterId returns the cluster the Search tests run against,
// skipping when no Search-enabled cluster was provided.
func polardbSearchAccClusterId(t *testing.T) string {
	t.Helper()
	clusterId := strings.TrimSpace(os.Getenv(polardbSearchClusterIdEnv))
	if clusterId == "" {
		t.Skipf("%s is not set: the Search acceptance tests need a cluster with the Search engine attached.", polardbSearchClusterIdEnv)
	}
	return clusterId
}

// polardbSearchAccDbName returns the database under test, defaulting to a
// dedicated one so the AutoETL lifecycle never touches user databases.
func polardbSearchAccDbName() string {
	dbName := strings.TrimSpace(os.Getenv(polardbSearchDbNameEnv))
	if dbName == "" {
		return fmt.Sprintf("tf_acc_search_%d", tfacctest.RandIntRange(10000, 99999))
	}
	return dbName
}

// TestAccAliCloudPolarDBSearch_basic doubles as the complete case (T01): the
// only user-configurable optional attribute of the resource is upgrade_policy,
// and the steps cover it on the create (sent as part of the create when the
// configuration carries it), the removal and the update paths, so no separate
// complete case is carried.
func TestAccAliCloudPolarDBSearch_basic(t *testing.T) {
	clusterId := polardbSearchAccClusterId(t)
	dbName := polardbSearchAccDbName()
	resourceId := "alicloud_polardb_search.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBSearchDestroy,
		Steps: []resource.TestStep{
			{
				// A create that carries upgrade_policy must send
				// UpgradeSearchVersion as part of the create: the state records
				// the attribute as the last policy sent, so a create that only
				// records it would leave the policy configured but never
				// delivered and never re-planned.
				Config: testAccAliCloudPolarDBSearchBasicWithUpgradePolicy(clusterId, dbName, "Auto"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringExact(fmt.Sprintf("%s:%s", clusterId, dbName))),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("db_cluster_id"), knownvalue.StringExact(clusterId)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("db_name"), knownvalue.StringExact(dbName)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("upgrade_policy"), knownvalue.StringExact("Auto")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
				},
			},
			{
				// Removing upgrade_policy is the configured-to-default transition
				// (T02): the state still records the policy the create sent, so
				// the plan (null) differs from the state ("Auto") and a real
				// Update runs. The update takes the removal branch, skips
				// UpgradeSearchVersion and records the policy as null while the
				// AutoETL stays enabled, which the removal semantics rely on.
				Config: testAccAliCloudPolarDBSearchBasic(clusterId, dbName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("upgrade_policy"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
				},
			},
			{
				// After the removal transition upgrade_policy is null in both the
				// configuration and the imported state, so the import verifies the
				// full state without an ignore.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Setting upgrade_policy back is the update path: the planned
				// value differs from the null state, so UpgradeSearchVersion runs
				// and the state records the policy again.
				Config: testAccAliCloudPolarDBSearchBasicWithUpgradePolicy(clusterId, dbName, "Auto"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("upgrade_policy"), knownvalue.StringExact("Auto")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.StringExact("true")),
				},
			},
			{
				// upgrade_policy is write-only: UpgradeSearchVersion is never read
				// back, so the import verification after the set-back ignores
				// exactly this attribute (recorded basis: no Describe API returns
				// the policy).
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"upgrade_policy"},
			},
		},
	})
}

// testAccCheckPolarDBSearchDestroy verifies the AutoETL was disabled: the
// status query keeps answering after the disable, so destruction is expressed
// as enabled != true rather than a missing query. The enabled verdict goes
// through the same polardb.SearchTruthy the resource read uses, so a gateway
// that answers the flag as a real bool cannot read as destroyed here while the
// read still sees it enabled.
func testAccCheckPolarDBSearchDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_polardb_search" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		clusterId, dbName, found := strings.Cut(rs.Primary.ID, ":")
		if !found || clusterId == "" || dbName == "" {
			return fmt.Errorf("destroy check: the Search AutoETL ID %q is not in the format <db_cluster_id>:<db_name>", rs.Primary.ID)
		}
		response, err := client.RpcGet("polardb", "2017-08-01", "DescribeSearchAutoETLStatus", map[string]interface{}{
			"DBClusterId": clusterId,
			"DbName":      dbName,
		}, nil)
		if err != nil {
			return fmt.Errorf("destroy check: calling DescribeSearchAutoETLStatus for cluster %s database %s: %v", clusterId, dbName, err)
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("destroy check: calling DescribeSearchAutoETLStatus for cluster %s database %s: the response carries no data object: %v", clusterId, dbName, response)
		}
		if polardb.SearchTruthy(data["enabled"]) {
			return fmt.Errorf("destroy check: the Search AutoETL of cluster %s database %s is still enabled", clusterId, dbName)
		}
	}
	return nil
}

func testAccAliCloudPolarDBSearchBasic(clusterId, dbName string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_search" "default" {
  db_cluster_id = "%s"
  db_name       = "%s"
}
`, clusterId, dbName)
}

func testAccAliCloudPolarDBSearchBasicWithUpgradePolicy(clusterId, dbName, upgradePolicy string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_search" "default" {
  db_cluster_id  = "%s"
  db_name        = "%s"
  upgrade_policy = "%s"
}
`, clusterId, dbName, upgradePolicy)
}

// TestUnitAliCloudPolarDBSearchResourceSchema pins the resource contract the
// implementation report is written against: the type name, the three
// operation timeouts and the RequiresReplace identity attributes.
func TestUnitAliCloudPolarDBSearchResourceSchema(t *testing.T) {
	r := polardb.NewSearchResource()

	var metadata fwresource.MetadataResponse
	r.Metadata(context.Background(), fwresource.MetadataRequest{ProviderTypeName: "alicloud"}, &metadata)
	if metadata.TypeName != "alicloud_polardb_search" {
		t.Fatalf("TypeName = %q, want alicloud_polardb_search", metadata.TypeName)
	}

	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}

	timeoutsBlock, ok := schemaResp.Schema.Blocks["timeouts"].(fwresourceschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T", schemaResp.Schema.Blocks["timeouts"])
	}
	if _, ok := timeoutsBlock.CustomType.(timeouts.Type); !ok {
		t.Fatalf("timeouts CustomType = %T, want timeouts.Type", timeoutsBlock.CustomType)
	}
	for _, operation := range []string{"create", "update", "delete"} {
		if _, ok := timeoutsBlock.Attributes[operation]; !ok {
			t.Errorf("timeouts is missing %q", operation)
		}
	}

	requiredIdentity := map[string]bool{"db_cluster_id": true, "db_name": true}
	for name := range requiredIdentity {
		attribute, ok := schemaResp.Schema.Attributes[name].(fwresourceschema.StringAttribute)
		if !ok {
			t.Fatalf("%s attribute is missing or is not a string attribute", name)
		}
		if !attribute.Required || len(attribute.PlanModifiers) != 1 {
			t.Fatalf("%s must stay Required with one plan modifier, got Required=%v modifiers=%d", name, attribute.Required, len(attribute.PlanModifiers))
		}
	}

	upgradePolicy, ok := schemaResp.Schema.Attributes["upgrade_policy"].(fwresourceschema.StringAttribute)
	if !ok {
		t.Fatal("upgrade_policy attribute is missing or is not a string attribute")
	}
	if !upgradePolicy.Optional || upgradePolicy.Required || upgradePolicy.Computed {
		t.Fatalf("upgrade_policy must stay Optional-only, got Optional=%v Required=%v Computed=%v", upgradePolicy.Optional, upgradePolicy.Required, upgradePolicy.Computed)
	}
	for _, name := range []string{"id", "region_id", "enabled", "enabled_at", "current_cluster", "search_cluster", "flink_cluster", "gdn", "link_summary"} {
		attribute, ok := schemaResp.Schema.Attributes[name].(fwresourceschema.StringAttribute)
		if !ok || !attribute.Computed || attribute.Required || attribute.Optional {
			t.Fatalf("%s must stay Computed-only, got ok=%v Computed=%v Required=%v Optional=%v", name, ok, attribute.Computed, attribute.Required, attribute.Optional)
		}
	}
}
