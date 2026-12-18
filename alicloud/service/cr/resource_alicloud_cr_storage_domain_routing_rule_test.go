// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cr_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	crsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cr"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Cr StorageDomainRoutingRule. >>> Resource test cases, automatically generated.
// Case storage-domain-routing-rule-test 11834
func TestAccAliCloudCrStorageDomainRoutingRule_basic11834(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_storage_domain_routing_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCrStorageDomainRoutingRuleMap11834)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrStorageDomainRoutingRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCrStorageDomainRoutingRuleBasicDependence11834)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
					},
					"instance_id": "${alicloud_cr_ee_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#":    "1",
						"instance_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "VPC",
						},
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-intranet.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou.aliyuncs.com",
							"endpoint_type":   "VPC",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "VPC",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#": "1",
					}),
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

func TestAccAliCloudCrStorageDomainRoutingRule_basic11834_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_storage_domain_routing_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCrStorageDomainRoutingRuleMap11834)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrStorageDomainRoutingRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCrStorageDomainRoutingRuleBasicDependence11834)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "VPC",
						},
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-intranet.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou.aliyuncs.com",
							"endpoint_type":   "VPC",
						},
					},
					"instance_id": "${alicloud_cr_ee_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#":    "3",
						"instance_id": acctest.CHECKSET,
					}),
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

// The API returns storage_domain with an https:// prefix while the configuration
// may omit it. The plan must stay empty in both directions.
func TestAccAliCloudCrStorageDomainRoutingRule_noHttpsPrefix(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_storage_domain_routing_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCrStorageDomainRoutingRuleMap11834)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrStorageDomainRoutingRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCrStorageDomainRoutingRuleBasicDependence11834)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
					},
					"instance_id": "${alicloud_cr_ee_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#":    "1",
						"instance_id": acctest.CHECKSET,
					}),
				),
			},
			{
				// Same configuration without the prefix: the plan must be empty.
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
					},
					"instance_id": "${alicloud_cr_ee_instance.default.id}",
				}),
				PlanOnly: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#": "1",
					}),
				),
			},
			{
				// The prefixed form documented by the API must not produce a diff either.
				Config: testAccConfig(map[string]interface{}{
					"routes": []map[string]interface{}{
						{
							"instance_domain": "${alicloud_cr_ee_instance.default.instance_name}-registry-vpc.cn-hangzhou.cr.aliyuncs.com",
							"storage_domain":  "https://${alicloud_cr_ee_instance.default.id}-registry.oss-cn-hangzhou-internal.aliyuncs.com",
							"endpoint_type":   "Internet",
						},
					},
					"instance_id": "${alicloud_cr_ee_instance.default.id}",
				}),
				PlanOnly: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routes.#": "1",
					}),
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

var AliCloudCrStorageDomainRoutingRuleMap11834 = map[string]string{
	"rule_id":     acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudCrStorageDomainRoutingRuleBasicDependence11834(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cr_ee_instance" "default" {
  payment_type   = "Subscription"
  period         = 1
  renew_period   = 1
  renewal_status = "AutoRenewal"
  instance_type  = "Advanced"
  instance_name  = var.name
}
`, name)
}

// Test Cr StorageDomainRoutingRule. <<< Resource test cases, automatically generated.
