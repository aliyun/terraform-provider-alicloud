package emrserverlessspark_test

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/emrserverlessspark"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccEmrServerlessSparkRegions() []config.Region {
	return []config.Region{"cn-hangzhou"}
}

// Workspaces created by the documented examples carry the documented default
// name, so the sweeper treats that prefix as its own cleanup target.
var emrServerlessSparkSweepDocPrefixes = []string{
	"terraform-example",
}

var emrServerlessSparkSweepTestPrefixes = []string{
	"tf-testAcc",
	"tf_testAcc",
	"tf_test_",
	"tf-test-",
	"testAcc",
}

func shouldSweepEmrServerlessSparkWorkspace(name string) bool {
	lowerName := strings.ToLower(name)
	for _, prefixes := range [][]string{emrServerlessSparkSweepTestPrefixes, emrServerlessSparkSweepDocPrefixes} {
		for _, prefix := range prefixes {
			if strings.HasPrefix(lowerName, strings.ToLower(prefix)) {
				return true
			}
		}
	}
	return false
}

func testSweepEmrServerlessSparkWorkspace(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %#v", err)
	}
	client := rawClient.(*client.AliyunClient)
	service := emrserverlessspark.NewService(client)

	workspaces, err := service.ListWorkspaces(context.Background(), map[string]*string{})
	if err != nil {
		return err
	}
	var failures []string
	for _, workspace := range workspaces {
		id, _ := workspace["workspaceId"].(string)
		name, _ := workspace["workspaceName"].(string)
		if !shouldSweepEmrServerlessSparkWorkspace(name) {
			log.Printf("[INFO] Skipping emr-serverless-spark workspace: %s", name)
			continue
		}
		log.Printf("[INFO] Deleting emr-serverless-spark workspace: %s (%s)", name, id)
		if err := service.DeleteWorkspace(context.Background(), id); err != nil && !errs.NotFoundError(err) {
			failures = append(failures, fmt.Sprintf("deleting workspace %s: %v", id, err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("sweeping emr-serverless-spark workspaces failed: %s", strings.Join(failures, "; "))
	}
	return nil
}

func init() {
	resource.AddTestSweepers("alicloud_emr_serverless_spark_workspace", &resource.Sweeper{
		Name: "alicloud_emr_serverless_spark_workspace",
		F:    testSweepEmrServerlessSparkWorkspace,
	})
}

// emrServerlessSparkCheckWorkspaceExists reads the workspace back through the
// service layer so the test fails when apply wrote state the API contradicts.
func emrServerlessSparkCheckWorkspaceExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no workspace ID is set")
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		object, err := emrserverlessspark.NewService(client).DescribeWorkspace(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		id, err := jsonpath.Get("$.workspaceId", object)
		if err != nil {
			return fmt.Errorf("the workspace %s has no workspaceId: %v", rs.Primary.ID, err)
		}
		if fmt.Sprint(id) != rs.Primary.ID {
			return fmt.Errorf("the workspace ID %s does not match the state %s", fmt.Sprint(id), rs.Primary.ID)
		}
		return nil
	}
}

func TestAccAliCloudEmrServerlessSparkWorkspace_basic(t *testing.T) {
	resourceId := "alicloud_emr_serverless_spark_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspace%d", rand)
	// OSS bucket names only accept lowercase letters, digits and hyphens.
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEmrServerlessSparkWorkspaceBasic(name, bucket),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "cu", "10"),
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttrPair(resourceId, "ram_role_name", "alicloud_ram_role.default", "name"),
					resource.TestCheckResourceAttr(resourceId, "status", "RUNNING"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_token"},
			},
		},
	})
}

func TestAccAliCloudEmrServerlessSparkWorkspace_complete(t *testing.T) {
	resourceId := "alicloud_emr_serverless_spark_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspace%d", rand)
	updatedName := fmt.Sprintf("tf-testAccEmrSparkWorkspaceUpd%d", rand)
	// OSS bucket names only accept lowercase letters, digits and hyphens.
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEmrServerlessSparkWorkspaceComplete(name, bucket, 10),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "cu", "10"),
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttrPair(resourceId, "ram_role_name", "alicloud_ram_role.default", "name"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
					resource.TestCheckResourceAttr(resourceId, "tags.For", "example"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.0"),
				),
			},
			{
				// Tag-only update: the Created value changes and the For key is
				// removed, so both the value-overwrite and untag paths run.
				Config: testAccEmrServerlessSparkWorkspaceCompleteTagChange(name, bucket),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "updated"),
					resource.TestCheckNoResourceAttr(resourceId, "tags.For"),
				),
			},
			{
				// Full update: the name and cu change and the tags go back to
				// the two-key set of the complete config, so the update path
				// must also overwrite the Created value and re-add the removed
				// For key.
				Config: testAccEmrServerlessSparkWorkspaceComplete(updatedName, bucket, 20),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", updatedName),
					resource.TestCheckResourceAttr(resourceId, "cu", "20"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
					resource.TestCheckResourceAttr(resourceId, "tags.For", "example"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_token"},
			},
		},
	})
}

// TestAccAliCloudEmrServerlessSparkWorkspace_omitOptionalUpdate pins the
// update behavior of the Optional+Computed attributes that also carry
// RequiresReplace. dlf_catalog_id and dlf_type stay unset for the whole test
// while step 2 additionally removes oss_bucket from the configuration:
// UseStateForUnknown plans the stored values instead of unknown ones, so the
// requires-replace guard never fires on the omitted attributes and the
// workspace keeps its identity in place. The create still sets oss_bucket
// because the product fails a create request without one (400
// NullPointerException from WorkspaceFactory, run 45971 request
// 01A23AE1-516C-5226-B336-E874ED6237D1, failed at step 1 before the update
// ran), so the omission is exercised where the product supports it: on the
// update.
func TestAccAliCloudEmrServerlessSparkWorkspace_omitOptionalUpdate(t *testing.T) {
	resourceId := "alicloud_emr_serverless_spark_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspaceOmit%d", rand)
	// OSS bucket names only accept lowercase letters, digits and hyphens.
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)
	workspaceId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				// The create matches the basic config — the product rejects a
				// create without oss_bucket — and leaves dlf_catalog_id and
				// dlf_type unset; the trailing check captures the id the update
				// step must preserve.
				Config: testAccEmrServerlessSparkWorkspaceBasic(name, bucket),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "cu", "10"),
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttrPair(resourceId, "ram_role_name", "alicloud_ram_role.default", "name"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttr(resourceId, "status", "RUNNING"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("not found: %s", resourceId)
						}
						if rs.Primary.ID == "" {
							return fmt.Errorf("no workspace ID is set")
						}
						workspaceId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				// oss_bucket leaves the configuration and only cu changes,
				// while dlf_catalog_id and dlf_type stay unset: the workspace
				// must keep its identity and its stored bucket instead of
				// being replaced.
				Config: testAccEmrServerlessSparkWorkspaceOmitOptional(name, bucket, 20),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					func(s *terraform.State) error {
						// Read the captured id at execution time: workspaceId
						// only takes its value once step 1 has run, so a
						// TestCheckResourceAttr written here would compare the
						// id against the pre-test empty string.
						if workspaceId == "" {
							return fmt.Errorf("step 1 did not capture a workspace id, so the in-place update cannot be verified")
						}
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("not found: %s", resourceId)
						}
						if rs.Primary.ID != workspaceId {
							return fmt.Errorf("workspace id changed from %s to %s, but an update that omits oss_bucket must keep the workspace in place", workspaceId, rs.Primary.ID)
						}
						return nil
					},
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "cu", "20"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_token"},
			},
		},
	})
}

// TestAccAliCloudEmrServerlessSparkWorkspace_emptyTags pins the tags = {}
// boundary the basic and complete cases leave uncovered: an explicit empty
// tag map must create, refresh and update as a stable known empty map instead
// of collapsing to null, which failed the apply with "Provider produced
// inconsistent result after apply" (HCL lifecycle run 58063, MR 31376074 head
// 0032fa96). Clearing the last tag through an update back to tags = {} must
// land on that same empty map. The import step ignores tags alongside
// client_token: import runs Read from a fresh state, and the
// null-versus-empty distinction of an applied tags = {} cannot be recovered
// from GetWorkspace.
func TestAccAliCloudEmrServerlessSparkWorkspace_emptyTags(t *testing.T) {
	resourceId := "alicloud_emr_serverless_spark_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspaceEmpty%d", rand)
	// OSS bucket names only accept lowercase letters, digits and hyphens.
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				// tags = {} plans a known empty map, so the applied state must
				// carry that empty map (tags.% = 0) rather than null.
				Config: testAccEmrServerlessSparkWorkspaceEmptyTags(name, bucket, true),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "cu", "10"),
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "oss_bucket", fmt.Sprintf("oss://%s/", bucket)),
					resource.TestCheckResourceAttrPair(resourceId, "ram_role_name", "alicloud_ram_role.default", "name"),
					resource.TestCheckResourceAttr(resourceId, "status", "RUNNING"),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "0"),
				),
			},
			{
				// tags grows from empty to one key, so the empty-to-nonempty
				// transition runs the tag path.
				Config: testAccEmrServerlessSparkWorkspaceEmptyTags(name, bucket, false),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "1"),
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
				),
			},
			{
				// tags returns to empty: the update untags the last key and the
				// state must land on the known empty map again.
				Config: testAccEmrServerlessSparkWorkspaceEmptyTags(name, bucket, true),
				Check: resource.ComposeTestCheckFunc(
					emrServerlessSparkCheckWorkspaceExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "tags.%", "0"),
					resource.TestCheckNoResourceAttr(resourceId, "tags.Created"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_token", "tags"},
			},
		},
	})
}

func emrServerlessSparkCheckWorkspaceDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := emrserverlessspark.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_emr_serverless_spark_workspace" {
			continue
		}
		_, err := service.DescribeWorkspace(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return err
		}
		return fmt.Errorf("the workspace %s still exists", rs.Primary.ID)
	}
	return nil
}

// ramRolePolicy trusts the EMR Serverless Spark service so the workspace can
// assume the role; the OSS policy lets the workspace reach its bucket.
const ramRolePolicy = `{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": ["spark.emr-serverless.aliyuncs.com"]
      }
    }
  ],
  "Version": "1"
}`

// testAccWorkspaceDependencies creates the OSS bucket and the trusted RAM
// role every workspace needs: CreateWorkspace rejects a request without
// ramRoleName and fails its internal workflow without a reachable bucket.
func testAccWorkspaceDependencies(bucket string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "default" {
  bucket = "%s"
}

resource "alicloud_ram_role" "default" {
  name        = "tf-testacc-emr-spark-role-%s"
  description = "Created by terraform acceptance test"
  assume_role_policy_document = <<EOF
%s
EOF
}

resource "alicloud_ram_role_policy_attachment" "default" {
  role_name   = alicloud_ram_role.default.name
  policy_name = "AliyunOSSFullAccess"
  policy_type = "System"
}
`, bucket, strings.TrimPrefix(bucket, "tf-testacc-emr-spark-oss-"), ramRolePolicy)
}

// testAccEmrServerlessSparkWorkspaceBasic creates a pay-as-you-go workspace
// with the smallest attribute set the product accepts.
func testAccEmrServerlessSparkWorkspaceBasic(name, bucket string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

%s

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name = var.name
  cu             = 10
  payment_type   = "PayAsYouGo"
  oss_bucket     = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name  = alicloud_ram_role.default.name
  tags = {
    Created = "TF"
  }
}
`, name, testAccWorkspaceDependencies(bucket))
}

// testAccEmrServerlessSparkWorkspaceOmitOptional matches the basic config but
// leaves every Optional+Computed+RequiresReplace attribute unset — oss_bucket,
// dlf_catalog_id and dlf_type — so an update from the basic config must keep
// the stored values in place instead of replacing the workspace.
func testAccEmrServerlessSparkWorkspaceOmitOptional(name, bucket string, cu int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

%s

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name = var.name
  cu             = %d
  payment_type   = "PayAsYouGo"
  ram_role_name  = alicloud_ram_role.default.name
  tags = {
    Created = "TF"
  }
}
`, name, testAccWorkspaceDependencies(bucket), cu)
}

// testAccEmrServerlessSparkWorkspaceComplete exercises every mutable
// attribute; the oss bucket is created by the test so the workspace has a
// real storage target.
func testAccEmrServerlessSparkWorkspaceComplete(name, bucket string, cu int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

%s

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name    = var.name
  cu                = %d
  payment_type      = "PayAsYouGo"
  oss_bucket        = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name     = alicloud_ram_role.default.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  tags = {
    Created = "TF"
    For     = "example"
  }
}
`, name, testAccWorkspaceDependencies(bucket), cu)
}

// testAccEmrServerlessSparkWorkspaceCompleteTagChange keeps the workspace
// unchanged and only rewrites the tags, so the update path must converge the
// changed Created value and remove the For key.
func testAccEmrServerlessSparkWorkspaceCompleteTagChange(name, bucket string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

%s

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name    = var.name
  cu                = 10
  payment_type      = "PayAsYouGo"
  oss_bucket        = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name     = alicloud_ram_role.default.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  tags = {
    Created = "updated"
  }
}
`, name, testAccWorkspaceDependencies(bucket))
}

// testAccEmrServerlessSparkWorkspaceEmptyTags matches the basic config but
// pins the tags boundary: empty carries tags = {} — the explicit empty map
// whose null read-back failed the apply — and the nonempty variant carries
// the single-entry map the clearing update starts from.
func testAccEmrServerlessSparkWorkspaceEmptyTags(name, bucket string, empty bool) string {
	tags := `  tags = {
    Created = "TF"
  }`
	if empty {
		tags = "  tags = {}"
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

%s

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name = var.name
  cu             = 10
  payment_type   = "PayAsYouGo"
  oss_bucket     = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name  = alicloud_ram_role.default.name
%s
}
`, name, testAccWorkspaceDependencies(bucket), tags)
}
