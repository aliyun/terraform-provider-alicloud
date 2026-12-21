package maxcompute_test

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudMaxComputeJobDataSource(t *testing.T) {
	instanceId := os.Getenv("MAX_COMPUTE_JOB_INSTANCE_ID")
	resourceId := "data.alicloud_max_compute_job.default"
	jobConfig := fmt.Sprintf(`
data "alicloud_max_compute_job" "default" {
  instance_id = %s
}
`, strconv.Quote(instanceId))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			if instanceId == "" {
				t.Skip("MAX_COMPUTE_JOB_INSTANCE_ID is not set; a real MaxCompute job cannot be constructed through the 2022-01-04 control-plane API")
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: jobConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", instanceId),
					resource.TestCheckResourceAttr(resourceId, "instance_id", instanceId),
					resource.TestCheckResourceAttrSet(resourceId, "tenant_id"),
					resource.TestCheckResourceAttrSet(resourceId, "region"),
					resource.TestCheckResourceAttrSet(resourceId, "job_owner"),
					resource.TestCheckResourceAttrSet(resourceId, "project"),
					resource.TestCheckResourceAttrSet(resourceId, "job_type"),
					resource.TestCheckResourceAttrSet(resourceId, "priority"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrSet(resourceId, "quota_nickname"),
					resource.TestCheckResourceAttrSet(resourceId, "quota_type"),
					resource.TestCheckResourceAttrSet(resourceId, "submitted_at_time"),
					resource.TestCheckResourceAttrSet(resourceId, "waiting_time"),
					resource.TestCheckResourceAttrSet(resourceId, "running_at_time"),
					resource.TestCheckResourceAttrSet(resourceId, "running_time"),
					resource.TestCheckResourceAttrSet(resourceId, "total_time"),
					resource.TestCheckResourceAttrSet(resourceId, "input_bytes"),
				),
			},
		},
	})
}

func TestAccAliCloudMaxComputeJobDataSource_notFound(t *testing.T) {
	jobConfig := `
data "alicloud_max_compute_job" "default" {
  instance_id = "2024010100000000tfaccnotexist"
}
`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      jobConfig,
				ExpectError: regexp.MustCompile(`(?s)alicloud_max_compute_job: job not found.*OBJECT_NOT_EXIST`),
			},
		},
	})
}
