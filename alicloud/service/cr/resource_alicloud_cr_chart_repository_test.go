package cr_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	crsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cr"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudCRChartRepository_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_chart_repository.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCRChartRepositoryMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrChartRepository")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%s%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCRChartRepositoryBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckCrChartRepositoryDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"repo_namespace_name": "${alicloud_cr_chart_namespace.default.namespace_name}",
					"instance_id":         "${alicloud_cr_chart_namespace.default.instance_id}",
					"repo_name":           name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"repo_namespace_name": acctest.CHECKSET,
						"instance_id":         acctest.CHECKSET,
						"repo_name":           name,
						"resource_group_id":   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"repo_type": "PUBLIC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"repo_type": "PUBLIC",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"summary": "summary_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"summary": "summary_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"repo_type": "PRIVATE",
					"summary":   "Summary_update_all",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"repo_type": "PRIVATE",
						"summary":   "Summary_update_all",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AlicloudCRChartRepositoryMap0 = map[string]string{
	"repo_name":           acctest.CHECKSET,
	"repo_namespace_name": acctest.CHECKSET,
}

// testAccCheckCrChartRepositoryDestroy tolerates INSTANCE_NOT_EXIST because
// this test provisions and destroys its own parent CR EE instance in the same
// stack; once the instance is released the chart repository cannot exist.
func testAccCheckCrChartRepositoryDestroy(s *terraform.State) error {
	service := crsvc.NewCrService(acctest.Provider.Meta().(*client.AliyunClient))
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cr_chart_repository" {
			continue
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource ID is not set")
		}
		_, err := service.DescribeCrChartRepository(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"INSTANCE_NOT_EXIST"}) || strings.Contains(err.Error(), "INSTANCE_NOT_EXIST") {
				continue
			}
			return errs.WrapError(err)
		}
		return fmt.Errorf("Chart Repository %s still exists", rs.Primary.ID)
	}
	return nil
}

func AlicloudCRChartRepositoryBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}

resource "alicloud_cr_ee_instance" "default" {
  payment_type   = "Subscription"
  period         = 1
  renew_period   = 0
  renewal_status = "ManualRenewal"
  instance_type  = "Advanced"
  instance_name  = var.name
}

resource "alicloud_cr_chart_namespace" "default" {
  instance_id    = alicloud_cr_ee_instance.default.id
  namespace_name = var.name
}

`, name)
}
