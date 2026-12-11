package emrserverlessspark_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudEmrServerlessSparkWorkspaces_basic(t *testing.T) {
	resourceId := "data.alicloud_emr_serverless_spark_workspaces.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspace%d", rand)
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)
	dependence := testAccEmrServerlessSparkWorkspaceBasic(name, bucket)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  ids = [alicloud_emr_serverless_spark_workspace.default.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.cu", "10"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.status", "RUNNING"),
					resource.TestCheckResourceAttrSet(resourceId, "workspaces.0.workspace_id"),
					resource.TestCheckResourceAttrSet(resourceId, "workspaces.0.create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "workspaces.0.region_id"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.tags.0.key", "Created"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.tags.0.value", "TF"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "names.0", name),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "workspaces.0.workspace_id", "alicloud_emr_serverless_spark_workspace.default", "id"),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name_regex = "^${var.name}$"
  tags = {
    Created = "TF"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name_regex = "^${var.name}$"
  tags = {
    Created = "NOT_MATCH"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name_regex = "^${var.name}$"
  status     = "RUNNING"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "1"),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name_regex = "^${var.name}$"
  status     = "TERMINATED"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "0"),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  ids = ["w-not-exist-workspace"]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.0", "w-not-exist-workspace"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudEmrServerlessSparkWorkspaces_name(t *testing.T) {
	resourceId := "data.alicloud_emr_serverless_spark_workspaces.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccEmrSparkWorkspace%d", rand)
	bucket := fmt.Sprintf("tf-testacc-emr-spark-oss-%d", rand)
	dependence := testAccEmrServerlessSparkWorkspaceBasic(name, bucket)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, testAccEmrServerlessSparkRegions())
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             emrServerlessSparkCheckWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				// The data block depends on the workspace so the read happens
				// after it exists instead of reusing a plan-time empty result.
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name       = var.name
  depends_on = [alicloud_emr_serverless_spark_workspace.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "workspaces.0.workspace_name", name),
				),
			},
			{
				Config: dependence + `
data "alicloud_emr_serverless_spark_workspaces" "default" {
  name = "tf-testAccEmrSparkWorkspace-not-exist"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "workspaces.#", "0"),
				),
			},
		},
	})
}
