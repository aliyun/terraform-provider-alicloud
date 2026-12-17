package cloudmonitorservice_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test CloudMonitorService EnterprisePublic. >>> Resource test cases, automatically generated.
// Case 5536
func TestAccAliCloudCloudMonitorServiceEnterprisePublic_basic5536(t *testing.T) {
	t.Skipf("Skipping alicloud_cloud_monitor_service_enterprise_public testing because of the service limitation that only run once per day.")
	t.Skipped()
	var v map[string]interface{}
	resourceId := "alicloud_cloud_monitor_service_enterprise_public.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudMonitorServiceEnterprisePublicMap5536)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCloudMonitorServiceServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudMonitorServiceEnterprisePublic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudmonitorserviceenterprisepublic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudMonitorServiceEnterprisePublicBasicDependence5536)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudCloudMonitorServiceEnterprisePublicMap5536 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudCloudMonitorServiceEnterprisePublicBasicDependence5536(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// TestAccAliCloudCloudMonitorServiceEnterprisePublic_idempotentTakeover covers the
// duplicate-activation scenario: applying the resource on an account that has already
// activated the cms enterprise (public) post-pay edition must not fail with
// "Has.effect.suit"; instead Create takes over the existing instance ID and Read fills
// create_time. The "duplicate" resource is created after "default" via depends_on, so
// its Create always meets an already activated account and always exercises the
// takeover branch, regardless of the initial account state.
// The service can only be activated once per day per account, so this case does not
// destroy the activation: on an already activated account both applies only take over
// the existing instance, while on a fresh account the first apply activates the
// service and leaves it activated. Destroy coverage of the fresh path stays in
// TestAccAliCloudCloudMonitorServiceEnterprisePublic_basic5536.
func TestAccAliCloudCloudMonitorServiceEnterprisePublic_idempotentTakeover(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_monitor_service_enterprise_public.default"
	duplicateId := "alicloud_cloud_monitor_service_enterprise_public.duplicate"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudMonitorServiceEnterprisePublicMap5536)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCloudMonitorServiceServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudMonitorServiceEnterprisePublic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudmonitorserviceenterprisepublic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudMonitorServiceEnterprisePublicIdempotentDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(duplicateId, "id"),
					resource.TestCheckResourceAttrSet(duplicateId, "create_time"),
					resource.TestCheckResourceAttrPair(duplicateId, "id", resourceId, "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func AlicloudCloudMonitorServiceEnterprisePublicIdempotentDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cloud_monitor_service_enterprise_public" "duplicate" {
    depends_on = [alicloud_cloud_monitor_service_enterprise_public.default]
}


`, name)
}

// Test CloudMonitorService EnterprisePublic. <<< Resource test cases, automatically generated.
