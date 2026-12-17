package elasticsearch_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/elasticsearch"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	essvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/elasticsearch"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const ElasticsearchInstanceCommonTestCase = `
data "alicloud_elasticsearch_zones" "default" {}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "default" {
	vpc_name   = "${var.name}"
	cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
	vswitch_name = "${var.name}"
	vpc_id       = "${alicloud_vpc.default.id}"
	cidr_block   = "172.16.0.0/21"
	zone_id      = "${data.alicloud_elasticsearch_zones.default.zones[0].id}"
}

resource "alicloud_security_group" "default" {
	name   = "${var.name}"
	vpc_id = "${alicloud_vpc.default.id}"
}

locals {
	vswitch_id        = alicloud_vswitch.default.id
	resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
	security_group    = alicloud_security_group.default.id
}
`

const DataNodeSpec = "elasticsearch.sn1ne.large"
const DataNodeSpecForUpdate = "elasticsearch.sn2ne.large"

const DataNodeAmount = "2"
const DataNodeAmountForUpdate = "3"

const DataNodeDisk = "20"
const DataNodeDiskForUpdate = "30"
const DataNodeDiskForEssdUpdate = "461"

const DataNodeSsdDiskType = "cloud_ssd"
const DataNodeEssdDiskType = "cloud_essd"

const DataNodeDiskPerformanceLevel1 = "PL1"
const DataNodeDiskPerformanceLevel2 = "PL2"

const DataNodeAmountForMultiZone = "4"
const DefaultZoneAmount = "2"

const MasterNodeSpec = "elasticsearch.sn1ne.large"
const MasterNodeSpecForUpdate = "elasticsearch.sn2ne.large"

const MasterNodeDiskType = "cloud_ssd"
const MasterNodeEssdDiskType = "cloud_essd"

const ClientNodeSpec = "elasticsearch.sn1ne.large"
const ClientNodeSpecForUpdate = "elasticsearch.sn2ne.large"

const ClientNodeAmount = "2"
const ClientNodeAmountForUpdate = "3"

const KibanaSpec = "elasticsearch.sn1ne.large"
const KibanaSpecForUpdate = "elasticsearch.sn2ne.large"

const WarmNodeSpec = "elasticsearch.sn1ne.large"
const WarmNodeSpecUpdate = "elasticsearch.sn1ne.xlarge"
const WarmNodeAmount = "3"
const WarmNodeAmountUpdate = "4"
const WarmNodeDiskSize = "500"
const WarmNodeDiskSizeUpdate = "500"
const WarmNodeDiskType = "cloud_efficiency"

const AutoRenewal = "AutoRenewal"
const NotRenewal = "NotRenewal"
const ManualRenewal = "ManualRenewal"

const Version55 = "7.10.0_with_X-Pack"
const Version716 = "7.16.2_with_X-Pack"

const Version77 = "7.7.1_with_X-Pack"

func TestAccAliCloudElasticsearchInstance_basic(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          Version716,
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,
					"instance_charge_type":             "PostPaid",
					"zone_count":                       "1",
					"resource_group_id":                "${local.resource_group_id}",
					"enable_kibana_public_network":     "true",
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${local.security_group}",
					"warm_node_amount":                 WarmNodeAmount,
					"warm_node_disk_size":              WarmNodeDiskSize,
					"warm_node_disk_encrypted":         "false",
					"warm_node_spec":                   WarmNodeSpec,
					"warm_node_disk_type":              WarmNodeDiskType,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                      name,
						"version":                          Version716,
						"data_node_spec":                   DataNodeSpec,
						"data_node_amount":                 DataNodeAmount,
						"data_node_disk_size":              DataNodeDisk,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
						"kibana_node_spec":                 KibanaSpec,
						"instance_charge_type":             "PostPaid",
						"zone_count":                       "1",
						"resource_group_id":                acctest.CHECKSET,
						"enable_kibana_public_network":     "true",
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
						"warm_node_amount":                 WarmNodeAmount,
						"warm_node_disk_size":              WarmNodeDiskSize,
						"warm_node_disk_encrypted":         "false",
						"warm_node_spec":                   WarmNodeSpec,
						"warm_node_disk_type":              WarmNodeDiskType,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       acctest.REMOVEKEY,
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"warm_node_amount":         WarmNodeAmountUpdate,
					"warm_node_disk_size":      WarmNodeDiskSizeUpdate,
					"warm_node_disk_encrypted": "false",
					"warm_node_spec":           WarmNodeSpecUpdate,
					"warm_node_disk_type":      WarmNodeDiskType,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"warm_node_amount":         WarmNodeAmountUpdate,
						"warm_node_disk_size":      WarmNodeDiskSizeUpdate,
						"warm_node_disk_encrypted": "false",
						"warm_node_spec":           WarmNodeSpecUpdate,
						"warm_node_disk_type":      WarmNodeDiskType,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "false",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${local.security_group}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Yourpassword1235",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Yourpassword1235",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name[:len(name)-1],
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name[:len(name)-1],
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_node_spec":                   DataNodeSpecForUpdate,
					"data_node_amount":                 DataNodeAmountForUpdate,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_size":              DataNodeDiskForEssdUpdate,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_node_spec":                   DataNodeSpecForUpdate,
						"data_node_amount":                 DataNodeAmountForUpdate,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_size":              DataNodeDiskForEssdUpdate,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel2,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_node_spec": KibanaSpecForUpdate,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_node_spec": KibanaSpecForUpdate,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"master_node_spec":      MasterNodeSpec,
					"master_node_disk_type": MasterNodeEssdDiskType,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"master_node_spec":      MasterNodeSpec,
						"master_node_disk_type": MasterNodeEssdDiskType,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"client_node_spec":   ClientNodeSpec,
					"client_node_amount": ClientNodeAmount,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_node_spec":   ClientNodeSpec,
						"client_node_amount": ClientNodeAmount,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol": "HTTP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"protocol": "HTTP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol": "HTTPS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"protocol": "HTTPS",
					}),
				),
			},
		},
	})
}

// Regression for issue 11614: an in-place update without any password source must not be blocked by the admin-pwd guard.
func TestAccAliCloudElasticsearchInstance_updateWithoutPassword(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse
	var instanceId string
	var adoptedImportedState bool

	t.Cleanup(func() {
		if adoptedImportedState || instanceId == "" || acctest.Provider == nil || acctest.Provider.Meta() == nil {
			return
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		action := fmt.Sprintf("/openapi/instances/%s", instanceId)
		if _, err := client.RoaDelete("elasticsearch", "2017-06-13", action, map[string]*string{}, nil, nil, true); err != nil {
			t.Logf("failed to delete the temporarily unmanaged elasticsearch instance %s: %s", instanceId, err)
		}
	})

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			// The forgot-and-reimport step needs removed blocks.
			tfversion.SkipBelow(tfversion.Version1_7_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          Version716,
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,
					"instance_charge_type":             "PostPaid",
					"zone_count":                       "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
						"version":     Version716,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil || rs.Primary.ID == "" {
						return "", fmt.Errorf("cannot find %s in state to capture its ID", resourceId)
					}
					instanceId = rs.Primary.ID
					return instanceId, nil
				},
			},
			{
				// Remove the password and change tags: no password source is left, the in-place update must not be blocked.
				Config: testAccConfig(map[string]interface{}{
					"password": acctest.REMOVEKEY,
					"tags": map[string]string{
						"Created": "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "1",
						"tags.Created": "TF",
					}),
				),
			},
			{
				// Import after the password removal: the state no longer carries any password source.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
			{
				// Terraform rejects an import into an address that is still managed, so forget the
				// Terraform-managed instance without destroying it. The next step re-imports it, which
				// produces the passwordless imported state that the following updates must run from.
				Config: resourceElasticsearchInstanceConfigDependence(name) + fmt.Sprintf(`
removed {
  from = %s
  lifecycle {
    destroy = false
  }
}
`, resourceId),
				Check: func(s *terraform.State) error {
					if _, ok := s.RootModule().Resources[resourceId]; ok {
						return fmt.Errorf("%s is still present in state after the removed block", resourceId)
					}
					return nil
				},
			},
			{
				// Adopt the unmanaged instance again and keep the imported state: it carries no
				// password source because the API never returns one.
				Config:             testAccConfig(map[string]interface{}{}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					if instanceId == "" {
						return "", fmt.Errorf("instance ID was not captured before the persistent import")
					}
					return instanceId, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					var imported *terraform.InstanceState
					for _, s := range states {
						if s != nil && s.ID == instanceId {
							if imported != nil {
								return fmt.Errorf("multiple imported states carry instance ID %s", instanceId)
							}
							imported = s
						}
					}
					if imported == nil {
						return fmt.Errorf("imported state for instance %s was not found", instanceId)
					}
					if v := imported.Attributes["password"]; v != "" {
						return fmt.Errorf("imported state unexpectedly carries a password")
					}
					adoptedImportedState = true
					return nil
				},
			},
			{
				// Only change tags again while no password source is configured.
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":   "2",
						"tags.For": "acceptance Test",
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil || rs.Primary.ID != instanceId {
							return fmt.Errorf("tags-only update from the imported state replaced %s instead of updating it in place", resourceId)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
			{
				// Configure the write-only password for the first time.
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
			{
				// Bump the write-only password version together with a new password value.
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         "YourPassword123!Update",
					"password_wo_version": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
			{
				// Removing password_wo_version changes it to an empty value; the tag update must not be blocked.
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         acctest.REMOVEKEY,
					"password_wo_version": acctest.REMOVEKEY,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
						"Owner":   "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": acctest.REMOVEKEY,
						"tags.%":              "3",
						"tags.Owner":          "TF",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
			{
				// Only change tags again after the write-only password was removed.
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":     "1",
						"tags.For":   acctest.REMOVEKEY,
						"tags.Owner": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "password_wo", "password_wo_version", "kibana_whitelist"},
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_version(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// Pin the scenario to a region whose inventory of the legacy data node spec
			// is verified to be available for the test account, as the multizone case
			// does; the default cn-beijing zones reject the spec at order time.
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          "7.16_with_X-Pack",
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,

					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
						"version":     acctest.REGEXMATCH + "^7.16.*_with_X-Pack",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"version": "8.5_with_X-Pack",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"version": acctest.REGEXMATCH + "8.5.*_with_X-Pack",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"warm_node_amount":         WarmNodeAmount,
					"warm_node_disk_size":      WarmNodeDiskSize,
					"warm_node_disk_encrypted": "false",
					"warm_node_spec":           WarmNodeSpec,
					"warm_node_disk_type":      WarmNodeDiskType,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"warm_node_amount":         WarmNodeAmount,
						"warm_node_disk_size":      WarmNodeDiskSize,
						"warm_node_disk_encrypted": "false",
						"warm_node_spec":           WarmNodeSpec,
						"warm_node_disk_type":      WarmNodeDiskType,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_multizone(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependenceKms)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// Pin the multizone scenario to a region whose KMS key quota and multi-zone
			// instance inventory are verified to be available for the test account.
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":            name,
					"vswitch_id":             "${local.vswitch_id}",
					"version":                Version716,
					"kms_encrypted_password": "${alicloud_kms_ciphertext.default.ciphertext_blob}",
					"kms_encryption_context": map[string]string{
						"name": name,
					},
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmountForMultiZone,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"master_node_spec":                 MasterNodeSpec,
					"master_node_disk_type":            MasterNodeEssdDiskType,
					"kibana_node_spec":                 KibanaSpec,
					"instance_charge_type":             "PostPaid",
					"zone_count":                       DefaultZoneAmount,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                      name,
						"version":                          Version716,
						"data_node_spec":                   DataNodeSpec,
						"data_node_amount":                 DataNodeAmountForMultiZone,
						"data_node_disk_size":              DataNodeDisk,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
						"master_node_spec":                 MasterNodeSpec,
						"master_node_disk_type":            MasterNodeEssdDiskType,
						"kibana_node_spec":                 KibanaSpec,
						"instance_charge_type":             "PostPaid",
						"zone_count":                       DefaultZoneAmount,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kms_encrypted_password": "${alicloud_kms_ciphertext.update.ciphertext_blob}",
					"kms_encryption_context": map[string]string{
						"name": name + "update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kms_encrypted_password":   acctest.CHECKSET,
						"kms_encryption_context.%": "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_encrypt_disk(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// Pin the scenario to a region whose inventory of the legacy data node spec
			// is verified to be available for the test account, as the multizone case
			// does; the default cn-beijing zones reject the spec at order time.
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          Version716,
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"data_node_disk_encrypted":         "true",
					"kibana_node_spec":                 KibanaSpec,
					"instance_charge_type":             "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":              name,
						"data_node_disk_encrypted": "true",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_prepaid_autorenew(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// Pin the scenario to a region whose inventory of the legacy data node spec
			// is verified to be available for the test account, as the multizone case
			// does; the default cn-beijing zones reject the spec at order time.
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          "7.16_with_X-Pack",
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,
					"zone_count":                       "1",
					"instance_charge_type":             "PrePaid",
					"period":                           "1",
					"renew_status":                     AutoRenewal,
					"auto_renew_duration":              "1",
					"renewal_duration_unit":            "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type":             "PrePaid",
						"version":                          "7.16.2_with_X-Pack",
						"data_node_spec":                   DataNodeSpec,
						"data_node_amount":                 DataNodeAmount,
						"data_node_disk_size":              DataNodeDisk,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
						"kibana_node_spec":                 KibanaSpec,
						"private_whitelist.#":              "1",
						"zone_count":                       "1",
						"renew_status":                     AutoRenewal,
						"auto_renew_duration":              "1",
						"renewal_duration_unit":            "M",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "period"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew_duration":   "1",
					"renewal_duration_unit": "Y",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew_duration":   "1",
						"renewal_duration_unit": "Y",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew_duration":   "3",
					"renewal_duration_unit": "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew_duration":   "3",
						"renewal_duration_unit": "M",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renew_status": ManualRenewal,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renew_status": ManualRenewal,
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"renew_status": NotRenewal,
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"renew_status": NotRenewal,
			//		}),
			//	),
			//},
			// pre paid to post paid
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_subscription_destroy(t *testing.T) {
	// A Subscription instance is destroyed directly without converting it to
	// post-paid first, so the delete path refunds the subscription through
	// BssOpenApi RefundInstance and then waits for the instance to be released.
	//
	// The already-released / repeated-destroy branch is exercised by
	// TestAccAliCloudElasticsearchInstance_subscription_destroy_already_released.
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          Version716,
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,
					"zone_count":                       "1",
					"payment_type":                     "Subscription",
					"period":                           "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":                     "Subscription",
						"version":                          "7.16.2_with_X-Pack",
						"data_node_spec":                   DataNodeSpec,
						"data_node_amount":                 DataNodeAmount,
						"data_node_disk_size":              DataNodeDisk,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
						"kibana_node_spec":                 KibanaSpec,
						"zone_count":                       "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "period"},
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_subscription_destroy_rejected(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse
	var instanceId, renewalOrderId string

	t.Cleanup(func() {
		// The destroy under test is expected to be rejected, so the instance and
		// any unpaid renewal order survive the test steps. Cancel the renewal
		// order first — a cancelled order does not release the paid instance —
		// then refund the instance whenever it still exists: an unreadable or
		// cancelled order status is not evidence that the subscription was
		// released, so it must not skip the last-chance refund. Responses that
		// mean a refund is already in flight are tolerated and the release is
		// still confirmed by the wait below.
		if instanceId == "" {
			return
		}
		if renewalOrderId != "" {
			if err := testAccCancelElasticsearchSubscriptionOrder(renewalOrderId); err != nil {
				t.Errorf("clean up renewal order %s: %s", renewalOrderId, err)
			}
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		service := essvc.NewElasticsearchServiceV2(client)
		_, describeErr := helper.RetryWithPolicy(context.Background(), testAccBssRetryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return service.DescribeElasticsearchInstance(instanceId)
		})
		if describeErr != nil {
			if errs.NotFoundError(describeErr) {
				return
			}
			// A Describe window that stayed unreadable is not evidence the
			// subscription was released: the last-chance refund below is still
			// attempted instead of skipped, so a transiently busy endpoint
			// cannot leak the paid instance. Real release failures surface in
			// the refund response or the release wait below.
			t.Logf("check Elasticsearch instance %s during cleanup failed; still attempting the refund: %s", instanceId, describeErr)
		}
		refundErr := testAccRefundElasticsearchSubscriptionInstance(instanceId)
		if refundErr != nil && !errs.IsExpectedErrors(refundErr, []string{"ResourceNotExists", "ExistRefundingOrderError", "ResourceStatusError"}) {
			t.Errorf("refund Elasticsearch instance %s during cleanup: %s", instanceId, refundErr)
			return
		}
		if refundErr != nil {
			t.Logf("Elasticsearch instance %s already has a pending refund during cleanup: %s", instanceId, refundErr)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{""}, 20*time.Minute, 10*time.Second, service.ElasticsearchInstanceStateRefreshFunc(instanceId, "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			if refundErr != nil {
				t.Errorf("wait for Elasticsearch instance %s release during cleanup: %s (last refund response: %v)", instanceId, err, refundErr)
			} else {
				t.Errorf("wait for Elasticsearch instance %s release during cleanup: %s", instanceId, err)
			}
		}
	})

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)
	instanceConfig := testAccConfig(map[string]interface{}{
		"description":                      name,
		"vswitch_id":                       "${local.vswitch_id}",
		"version":                          Version716,
		"password":                         "Yourpassword1234",
		"data_node_spec":                   DataNodeSpec,
		"data_node_amount":                 DataNodeAmount,
		"data_node_disk_size":              DataNodeDisk,
		"data_node_disk_type":              DataNodeEssdDiskType,
		"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
		"kibana_node_spec":                 KibanaSpec,
		"zone_count":                       "1",
		"payment_type":                     "Subscription",
		"period":                           "1",
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: instanceConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
						"version":      "7.16.2_with_X-Pack",
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("resource %s has no instance id in state", resourceId)
						}
						instanceId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "period"},
			},
			{
				Config:  instanceConfig,
				Destroy: true,
				PreConfig: func() {
					orderId, paymentStatus, err := testAccRenewElasticsearchSubscriptionInstance(instanceId)
					if orderId != "" {
						renewalOrderId = orderId
					}
					if err != nil {
						t.Fatalf("create renewal order for Elasticsearch instance %s: %s", instanceId, err)
					}
					if !strings.EqualFold(paymentStatus, "unpaid") {
						t.Fatalf("renewal order %s for Elasticsearch instance %s has payment status %q; required unpaid fixture was not created", renewalOrderId, instanceId, paymentStatus)
					}
					if err := testAccRequireElasticsearchInstanceStatus(instanceId, "active"); err != nil {
						t.Fatalf("unpaid renewal precondition: %s", err)
					}
				},
				ExpectError: regexp.MustCompile(`ExistUnPaidOrderError`),
			},
			{
				Config: instanceConfig,
				Check: func(s *terraform.State) (checkErr error) {
					defer func() {
						if err := testAccCancelElasticsearchSubscriptionOrder(renewalOrderId); err != nil {
							checkErr = errors.Join(checkErr, fmt.Errorf("cancel unpaid renewal order %s: %w", renewalOrderId, err))
						}
					}()
					return resource.ComposeTestCheckFunc(
						func(s *terraform.State) error {
							rs, ok := s.RootModule().Resources[resourceId]
							if !ok || rs.Primary == nil {
								return fmt.Errorf("resource %s was removed from state after rejected destroy", resourceId)
							}
							if rs.Primary.ID != instanceId {
								return fmt.Errorf("resource %s has id %q after rejected destroy, expected %q", resourceId, rs.Primary.ID, instanceId)
							}
							return nil
						},
						func(s *terraform.State) error {
							return testAccRequireElasticsearchInstanceStatus(instanceId, "active")
						},
						func(s *terraform.State) error {
							status, err := testAccElasticsearchSubscriptionOrderStatus(renewalOrderId, instanceId)
							if err != nil {
								return err
							}
							if !strings.EqualFold(status, "unpaid") {
								return fmt.Errorf("renewal order %s has payment status %q after rejected destroy, expected unpaid", renewalOrderId, status)
							}
							return nil
						},
					)(s)
				},
			},
			{
				Config:  instanceConfig,
				Destroy: true,
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_subscription_destroy_already_released(t *testing.T) {
	// A Subscription instance that was already refunded/released outside
	// Terraform must still be destroyable (idempotent). The instance is refunded
	// in the PreConfig of a destroy-only step, so the provider delete path meets
	// either a refund that is already accepted (ExistRefundingOrderError /
	// ResourceNotExists) or an already released instance (Describe NotFound).
	// The pre-destroy Check proves that the target ES resource was still tracked
	// and that its Delete function is included in the destroy plan.
	var instance *elasticsearch.DescribeInstanceResponse
	var instanceId string

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)
	instanceConfig := testAccConfig(map[string]interface{}{
		"description":                      name,
		"vswitch_id":                       "${local.vswitch_id}",
		"version":                          Version716,
		"password":                         "Yourpassword1234",
		"data_node_spec":                   DataNodeSpec,
		"data_node_amount":                 DataNodeAmount,
		"data_node_disk_size":              DataNodeDisk,
		"data_node_disk_type":              DataNodeEssdDiskType,
		"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
		"kibana_node_spec":                 KibanaSpec,
		"zone_count":                       "1",
		"payment_type":                     "Subscription",
		"period":                           "1",
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: instanceConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
						"version":      "7.16.2_with_X-Pack",
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						instanceId = rs.Primary.ID
						if instanceId == "" {
							return fmt.Errorf("resource %s has an empty id", resourceId)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "period"},
			},
			{
				// Destroy-only step: PreConfig refunds the instance outside
				// Terraform right before destroy, so the destroy path runs
				// against an instance that is already being released. The Check
				// receives the state captured before destroy and proves that the
				// target ES resource was still tracked with the same instance ID.
				Config:  instanceConfig,
				Destroy: true,
				PreConfig: func() {
					if err := testAccRefundElasticsearchSubscriptionInstance(instanceId); err != nil {
						t.Fatalf("external refund of Elasticsearch instance %s failed: %s", instanceId, err)
					}
				},
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil {
						return fmt.Errorf("resource %s was already absent before destroy, the idempotent delete path was not exercised", resourceId)
					}
					if rs.Primary.ID != instanceId {
						return fmt.Errorf("resource %s has id %q before destroy, expected %q", resourceId, rs.Primary.ID, instanceId)
					}
					return nil
				},
			},
		},
	})
}

func testAccRenewElasticsearchSubscriptionInstance(instanceId string) (string, string, error) {
	if instanceId == "" {
		return "", "", fmt.Errorf("empty instance id")
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	productType := "elasticsearchpre"
	if client.IsInternationalAccount() {
		productType = "elasticsearchpre_intl"
	}
	request := map[string]interface{}{
		"InstanceId":  instanceId,
		"ClientToken": helper.BuildClientToken("RenewInstance"),
		"ProductCode": "elasticsearch",
		"ProductType": productType,
		"RenewPeriod": 1,
	}
	response, err := client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", "RenewInstance", make(map[string]interface{}), request, false, "")
	if err != nil {
		return "", "", err
	}
	data, ok := response["Data"].(map[string]interface{})
	if !ok || response["Success"] != true || response["Code"] != "Success" {
		return "", "", fmt.Errorf("renewal was rejected: code=%v", response["Code"])
	}
	orderId := fmt.Sprint(data["OrderId"])
	if orderId == "" || orderId == "<nil>" {
		return "", "", fmt.Errorf("renewal returned no order id")
	}
	paymentStatus, err := testAccElasticsearchSubscriptionOrderStatus(orderId, instanceId)
	if err != nil {
		return orderId, "", err
	}
	log.Printf("[INFO] Elasticsearch instance %s renewal order %s has payment status %s", instanceId, orderId, paymentStatus)
	return orderId, paymentStatus, nil
}

// testAccBssRetryTimeout bounds the transient retries the subscription cleanup
// helpers apply around their BssOpenApi calls, mirroring the production delete
// path's bounded retry budgets instead of giving up after one response.
const testAccBssRetryTimeout = time.Minute

// testAccBssReadPolicy / testAccBssWritePolicy match the transient policies the
// production delete path uses for the same BssOpenApi operations: BSS answers
// SystemBusyError and InternalError envelopes under load, and business
// rejections (tolerated codes in the callers) stay non-retryable.
func testAccBssReadPolicy() helper.RetryPolicy {
	return helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError", "InternalError")
}

func testAccBssWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraCodes("SystemBusyError", "InternalError")
}

func testAccElasticsearchSubscriptionOrderStatus(orderId, instanceId string) (string, error) {
	if orderId == "" {
		return "", fmt.Errorf("empty order id")
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	response, err := helper.RetryWithPolicy(context.Background(), testAccBssRetryTimeout, testAccBssReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", "GetOrderDetail", make(map[string]interface{}), map[string]interface{}{"OrderId": orderId}, false, "")
	})
	if err != nil {
		return "", err
	}
	data, ok := response["Data"].(map[string]interface{})
	if !ok || response["Success"] != true || response["Code"] != "Success" {
		return "", fmt.Errorf("order detail was rejected: code=%v", response["Code"])
	}
	orderList, ok := data["OrderList"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("order %s has no order list", orderId)
	}
	orders, ok := orderList["Order"].([]interface{})
	if !ok {
		return "", fmt.Errorf("order %s has no order entries", orderId)
	}
	for _, item := range orders {
		order, ok := item.(map[string]interface{})
		if !ok || fmt.Sprint(order["OrderId"]) != orderId {
			continue
		}
		if instanceId != "" {
			var instanceIds []string
			if err := json.Unmarshal([]byte(fmt.Sprint(order["InstanceIDs"])), &instanceIds); err != nil {
				return "", fmt.Errorf("order %s has invalid instance ids: %w", orderId, err)
			}
			matched := false
			for _, id := range instanceIds {
				if id == instanceId {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		paymentStatus := fmt.Sprint(order["PaymentStatus"])
		if paymentStatus == "" || paymentStatus == "<nil>" {
			return "", fmt.Errorf("order %s has no payment status", orderId)
		}
		return paymentStatus, nil
	}
	return "", fmt.Errorf("order %s for instance %s was not found", orderId, instanceId)
}

func testAccCancelElasticsearchSubscriptionOrder(orderId string) error {
	if orderId == "" {
		return fmt.Errorf("empty order id")
	}
	paymentStatus, err := testAccElasticsearchSubscriptionOrderStatus(orderId, "")
	if err != nil {
		return err
	}
	if strings.EqualFold(paymentStatus, "cancelled") {
		return nil
	}
	if !strings.EqualFold(paymentStatus, "unpaid") {
		return fmt.Errorf("renewal order %s has payment status %q; only an unpaid order can be cancelled", orderId, paymentStatus)
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	response, err := helper.RetryWithPolicy(context.Background(), testAccBssRetryTimeout, testAccBssWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", "CancelOrder", make(map[string]interface{}), map[string]interface{}{"OrderId": orderId}, false, "")
	})
	if err != nil {
		return err
	}
	if response["Success"] != true || response["Code"] != "Success" {
		return fmt.Errorf("cancel order was rejected: code=%v", response["Code"])
	}
	paymentStatus, err = testAccElasticsearchSubscriptionOrderStatus(orderId, "")
	if err != nil {
		return err
	}
	if !strings.EqualFold(paymentStatus, "cancelled") {
		return fmt.Errorf("renewal order %s has payment status %q after cancellation, expected cancelled", orderId, paymentStatus)
	}
	return nil
}

func testAccRequireElasticsearchInstanceStatus(instanceId, expected string) error {
	if instanceId == "" {
		return fmt.Errorf("empty instance id")
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	instance, err := essvc.NewElasticsearchServiceV2(client).DescribeElasticsearchInstance(instanceId)
	if err != nil {
		return err
	}
	if status := fmt.Sprint(instance["status"]); !strings.EqualFold(status, expected) {
		return fmt.Errorf("Elasticsearch instance %s has status %q, expected %q", instanceId, status, expected)
	}
	return nil
}

// testAccRefundElasticsearchSubscriptionInstance refunds a Subscription
// instance through BssOpenApi outside Terraform, so the container test can
// destroy an instance that is already being released.
func testAccRefundElasticsearchSubscriptionInstance(instanceId string) error {
	if instanceId == "" {
		return fmt.Errorf("empty instance id")
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	productType := "elasticsearchpre"
	if client.IsInternationalAccount() {
		productType = "elasticsearchpre_intl"
	}
	request := map[string]interface{}{
		"InstanceId":         instanceId,
		"ClientToken":        helper.BuildClientToken("RefundInstance"),
		"ImmediatelyRelease": "1",
		"ProductCode":        "elasticsearch",
		"ProductType":        productType,
	}
	response, err := helper.RetryWithPolicy(context.Background(), testAccBssRetryTimeout, testAccBssWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", "RefundInstance", make(map[string]interface{}), request, false, "")
	})
	log.Printf("[INFO] External refund of Elasticsearch instance %s: response=%#v error=%v", instanceId, response, err)
	if err != nil {
		return fmt.Errorf("external refund of Elasticsearch instance %s failed: %s", instanceId, err)
	}
	return nil
}

func TestAccAliCloudElasticsearchInstance_network(t *testing.T) {
	var instance *elasticsearch.DescribeInstanceResponse

	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, elasticsearchNetworkMap)

	serviceFunc := func() interface{} {
		return essvc.NewElasticsearchService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &instance, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testAccES%s%d", acctest.DefaultRegionToTest, rand)
	if len(name) > 30 {
		name = name[:30]
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceElasticsearchInstanceConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// Pin the scenario to a region whose inventory of the legacy data node spec
			// is verified to be available for the test account, as the multizone case
			// does; the default cn-beijing zones reject the spec at order time.
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.ChengDu})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name,
					"vswitch_id":                       "${local.vswitch_id}",
					"version":                          Version716,
					"password":                         "Yourpassword1234",
					"data_node_spec":                   DataNodeSpec,
					"data_node_amount":                 DataNodeAmount,
					"data_node_disk_size":              DataNodeDisk,
					"data_node_disk_type":              DataNodeEssdDiskType,
					"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
					"kibana_node_spec":                 KibanaSpec,
					"instance_charge_type":             "PostPaid",
					"zone_count":                       "1",
					"enable_public":                    "true",
					"enable_kibana_private_network":    "false",
					"enable_kibana_public_network":     "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                      name,
						"version":                          Version716,
						"password":                         "Yourpassword1234",
						"data_node_spec":                   DataNodeSpec,
						"data_node_amount":                 DataNodeAmount,
						"data_node_disk_size":              DataNodeDisk,
						"data_node_disk_type":              DataNodeEssdDiskType,
						"data_node_disk_performance_level": DataNodeDiskPerformanceLevel1,
						"kibana_node_spec":                 KibanaSpec,
						"instance_charge_type":             "PostPaid",
						"zone_count":                       "1",
						"enable_public":                    "true",
						"enable_kibana_private_network":    "false",
						"enable_kibana_public_network":     "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_public_network": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_public_network": "true",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${local.security_group}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_public_network": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_public_network": "false",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "false",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_public_network": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_public_network": "true",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "true",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_whitelist": []string{"192.0.0.1/32", "127.0.0.1/32"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_whitelist.#": "2",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"public_whitelist": []string{"192.168.0.0/24", "127.0.0.1/32"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"public_whitelist.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_whitelist": []string{"192.168.0.0/24", "127.0.0.1/32"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_whitelist.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"setting_config": map[string]string{
						"\"action.auto_create_index\"":         "+.*,-*",
						"\"action.destructive_requires_name\"": "false",
						"\"xpack.security.audit.enabled\"":     "true",
						"\"xpack.watcher.enabled\"":            "false",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"setting_config.action.auto_create_index":         "+.*,-*",
						"setting_config.action.destructive_requires_name": "false",
						"setting_config.xpack.security.audit.enabled":     "true",
						"setting_config.xpack.watcher.enabled":            "false",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${local.security_group}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"enable_public": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_public": "false",
					}),
				),
			},
		},
	})
}

var elasticsearchMap = map[string]string{
	"description":                      acctest.CHECKSET,
	"data_node_spec":                   acctest.CHECKSET,
	"data_node_amount":                 acctest.CHECKSET,
	"data_node_disk_size":              acctest.CHECKSET,
	"data_node_disk_type":              acctest.CHECKSET,
	"data_node_disk_performance_level": acctest.CHECKSET,
	"instance_charge_type":             acctest.CHECKSET,
	"status":                           "active",
	"enable_public":                    "false",
	"enable_kibana_public_network":     "true",
	"enable_kibana_private_network":    "false",
	"id":                               acctest.CHECKSET,
	"vswitch_id":                       acctest.CHECKSET,
}

var elasticsearchNetworkMap = map[string]string{}

func resourceElasticsearchInstanceConfigDependence(name string) string {
	return fmt.Sprintf(`
    %s
	variable "name" {
		default = "%s"
	}
	`, ElasticsearchInstanceCommonTestCase, name)
}

func resourceElasticsearchInstanceConfigDependenceKms(name string) string {
	return fmt.Sprintf(`
    %s
	variable "name" {
		default = "%s"
	}

	resource "alicloud_kms_key" "default" {
  		description            = var.name
  		status                 = "Enabled"
  		pending_window_in_days = 7
	}

	resource "alicloud_kms_ciphertext" "default" {
  		key_id    = alicloud_kms_key.default.id
  		plaintext = "YourPassword1234!"
  		encryption_context = {
    		"name" = var.name
  		}
	}

	resource "alicloud_kms_ciphertext" "update" {
  		key_id    = alicloud_kms_key.default.id
  		plaintext = "YourPassword1234!update"
  		encryption_context = {
    		"name" = "${var.name}update"
  		}
	}
	
	`, ElasticsearchInstanceCommonTestCase, name)
}

// Test Elasticsearch Instance. >>> Resource test cases, automatically generated.
// Case 创建包含-描述-资源组-Protocol 11468
func TestAccAliCloudElasticsearchInstance_basic11468(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11468)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11468)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "创建包含-描述-资源组-Protocol",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.n4.small",
							"disk":   "0",
						},
					},
					"payment_type":             "PayAsYouGo",
					"vswitch_id":               "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category":        "x-pack",
					"kibana_private_whitelist": []string{},
					"protocol":                 "HTTP",
					"version":                  "7.10.0_with_X-Pack",
					"password":                 "Admain@123",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.sn1ne.large.new",
							"disk":              "20",
							"performance_level": "PL1",
							"disk_encryption":   "true",
							"amount":            "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":                 "1",
						"description":                "创建包含-描述-资源组-Protocol",
						"payment_type":               "PayAsYouGo",
						"instance_category":          "x-pack",
						"kibana_private_whitelist.#": "0",
						"protocol":                   "HTTP",
						"version":                    "7.10.0_with_X-Pack",
						"password":                   "Admain@123",
						"resource_group_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11468 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11468(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case IS 11477
func TestAccAliCloudElasticsearchInstance_basic11477(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11477)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11477)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "IS",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.n4.small",
							"disk":   "0",
						},
					},
					"payment_type":             "PayAsYouGo",
					"vswitch_id":               "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category":        "IS",
					"kibana_private_whitelist": []string{},
					"public_whitelist":         []string{},
					"version":                  "7.10.0_with_X-Pack",
					"password":                 "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"spec":   "openstore.hybrid.i2.2xlarge",
							"amount": "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":                 "1",
						"description":                "IS",
						"payment_type":               "PayAsYouGo",
						"instance_category":          "IS",
						"kibana_private_whitelist.#": "0",
						"public_whitelist.#":         "0",
						"version":                    "7.10.0_with_X-Pack",
						"password":                   "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11477 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11477(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 开Kibana私网并修改白名单 11518
func TestAccAliCloudElasticsearchInstance_basic11518(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11518)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11518)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "开Kibana私网并修改白名单",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"description":  "开Kibana私网并修改白名单",
						"payment_type": "PayAsYouGo",
						"version":      "7.10.0_with_X-Pack",
						"password":     "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type":                "UPGRADE",
					"public_whitelist":                 []string{},
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${alicloud_security_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type":                "UPGRADE",
						"public_whitelist.#":               "0",
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_public": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_public": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network":    "true",
					"kibana_private_security_group_id": "${alicloud_security_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network":    "true",
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11518 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11518(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

resource "alicloud_security_group" "default" {
  description         = "terraform2"
  security_group_name = "terraform2"
  security_group_type = "normal"
  vpc_id              = alicloud_vpc.defaultLPXHTQ.id
}

`, name)
}

// Case 开Kibana公网并修改白名单 11519
func TestAccAliCloudElasticsearchInstance_basic11519(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11519)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11519)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "开Kibana公网并修改白名单",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"description":  "开Kibana公网并修改白名单",
						"payment_type": "PayAsYouGo",
						"version":      "7.10.0_with_X-Pack",
						"password":     "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type":            "UPGRADE",
					"public_whitelist":             []string{},
					"enable_kibana_public_network": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type":            "UPGRADE",
						"public_whitelist.#":           "0",
						"enable_kibana_public_network": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_private_whitelist": []string{},
					"kibana_whitelist": []string{
						"0.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_private_whitelist.#": "0",
						"kibana_whitelist.#":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_whitelist": []string{
						"1.0.0.0/24", "3.0.0.0/24", "2.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_whitelist.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_public_network": "false",
					"kibana_whitelist":             []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_public_network": "false",
						"kibana_whitelist.#":           acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11519 = map[string]string{
	"status":      acctest.CHECKSET,
	"domain":      acctest.CHECKSET,
	"kibana_port": acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"public_port": acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11519(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case tag 11456
func TestAccAliCloudElasticsearchInstance_basic11456(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11456)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11456)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count": "1",
					"vswitch_id": "${alicloud_vswitch.defaultAislbL.id}",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"description":  "Tag",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"payment_type": "PayAsYouGo",
						"description":  "Tag",
						"version":      "7.10.0_with_X-Pack",
						"password":     "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11456 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11456(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 开Kibana私网并修改白名单 11520
func TestAccAliCloudElasticsearchInstance_basic11520(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11520)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11520)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "开Kibana私网并修改白名单",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"description":  "开Kibana私网并修改白名单",
						"payment_type": "PayAsYouGo",
						"version":      "7.10.0_with_X-Pack",
						"password":     "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
					"public_whitelist":  []string{},
					"private_whitelist": []string{
						"1.0.0.0/24", "3.0.0.0/24", "2.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type":   "UPGRADE",
						"public_whitelist.#":  "0",
						"private_whitelist.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_whitelist": []string{
						"1.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_whitelist.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11520 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11520(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 创建包含公私网-白名单 11469
func TestAccAliCloudElasticsearchInstance_basic11469(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11469)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11469)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count": "1",
					"master_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_essd",
							"amount":    "3",
							"spec":      "elasticsearch.sn1ne.large.new",
							"disk":      "20",
						},
					},
					"description": "创建包含公私网-白名单",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.n4.small",
							"disk":   "0",
						},
					},
					"payment_type":             "PayAsYouGo",
					"vswitch_id":               "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category":        "x-pack",
					"enable_public":            "false",
					"kibana_private_whitelist": []string{},
					"public_whitelist":         []string{},
					"kibana_whitelist": []string{
						"127.0.0.1/32"},
					"enable_kibana_public_network":  "true",
					"enable_kibana_private_network": "false",
					"private_whitelist": []string{
						"10.0.10.0/24"},
					"version":  "7.10.0_with_X-Pack",
					"password": "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"amount":            "2",
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.sn1ne.large.new",
							"disk":              "20",
							"performance_level": "PL1",
							"disk_encryption":   "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":                    "1",
						"description":                   "创建包含公私网-白名单",
						"payment_type":                  "PayAsYouGo",
						"instance_category":             "x-pack",
						"enable_public":                 "false",
						"kibana_private_whitelist.#":    "0",
						"public_whitelist.#":            "0",
						"kibana_whitelist.#":            "1",
						"enable_kibana_public_network":  "true",
						"enable_kibana_private_network": "false",
						"private_whitelist.#":           "1",
						"version":                       "7.10.0_with_X-Pack",
						"password":                      "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11469 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11469(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 修改SettingConfig 11508
func TestAccAliCloudElasticsearchInstance_basic11508(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11508)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11508)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "修改SettingConfig",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "修改SettingConfig",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
					"update_strategy":   "intelligent",
					"setting_config": map[string]string{
						"\"action.auto_create_index\"":         "+.*,-*",
						"\"action.destructive_requires_name\"": "false",
						"\"xpack.security.audit.enabled\"":     "true",
						"\"xpack.watcher.enabled\"":            "false",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type":                               "UPGRADE",
						"setting_config.action.auto_create_index":         "+.*,-*",
						"setting_config.action.destructive_requires_name": "false",
						"setting_config.xpack.security.audit.enabled":     "true",
						"setting_config.xpack.watcher.enabled":            "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11508 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11508(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 修改KibanaConfiguration 11514
func TestAccAliCloudElasticsearchInstance_basic11514(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11514)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11514)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "修改KibanaConfiguration",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "修改KibanaConfiguration",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_configuration": []map[string]interface{}{
						{
							"spec": "elasticsearch.sn2ne.xlarge",
						},
					},
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11514 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11514(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 开es公网并修改白名单 11516
func TestAccAliCloudElasticsearchInstance_basic11516(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11516)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11516)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "开es公网并修改白名单",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"description":  "开es公网并修改白名单",
						"payment_type": "PayAsYouGo",
						"version":      "7.10.0_with_X-Pack",
						"password":     "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_public":     "true",
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_public":     "true",
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"public_whitelist": []string{
						"1.0.0.0/24", "3.0.0.0/24", "2.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"public_whitelist.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"public_whitelist": []string{
						"1.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"public_whitelist.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_public":    "false",
					"public_whitelist": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_public":      "false",
						"public_whitelist.#": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11516 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11516(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case PVL 11480
func TestAccAliCloudElasticsearchInstance_basic11480(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11480)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11480)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "PVL",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.large.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"version":                          "7.10.0_with_X-Pack",
					"password":                         "Admain@123",
					"kibana_private_security_group_id": "${alicloud_security_group.defaultfyX8IE.id}",
					"enable_kibana_private_network":    "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":                       "1",
						"description":                      "PVL",
						"payment_type":                     "PayAsYouGo",
						"version":                          "7.10.0_with_X-Pack",
						"password":                         "Admain@123",
						"kibana_private_security_group_id": acctest.CHECKSET,
						"enable_kibana_private_network":    "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":                       "${alicloud_vswitch.defaultAislbL.id}",
					"kibana_private_security_group_id": "${alicloud_security_group.default5tuoQf.id}",
					"order_action_type":                "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_private_security_group_id": acctest.CHECKSET,
						"order_action_type":                "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_private_security_group_id": "${alicloud_security_group.defaultfyX8IE.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_private_security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_kibana_private_network": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_kibana_private_network": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11480 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11480(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

resource "alicloud_security_group" "default5tuoQf" {
  description         = "terraform"
  security_group_name = "terraform"
  security_group_type = "normal"
  vpc_id              = alicloud_vpc.defaultLPXHTQ.id
}

resource "alicloud_security_group" "defaultfyX8IE" {
  description         = "terraform2"
  security_group_name = "terraform2"
  security_group_type = "normal"
  vpc_id              = alicloud_vpc.defaultLPXHTQ.id
}

`, name)
}

// Case Update_描述-密码-https-http 11506
func TestAccAliCloudElasticsearchInstance_basic11506(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11506)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11506)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_描述-密码-https-http",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_描述-密码-https-http",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "描述-密码-https-http",
					"force":             "false",
					"order_action_type": "UPGRADE",
					"protocol":          "HTTPS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "描述-密码-https-http",
						"force":             "false",
						"order_action_type": "UPGRADE",
						"protocol":          "HTTPS",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Admain@321",
					"protocol": "HTTP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Admain@321",
						"protocol": "HTTP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11506 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11506(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case Update_NodeAmount 11515
func TestAccAliCloudElasticsearchInstance_basic11515(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11515)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11515)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_NodeAmount",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_NodeAmount",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "4",
						},
					},
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11515 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11515(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case Update_DataNodeConfiguration 11512
func TestAccAliCloudElasticsearchInstance_basic11512(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11512)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11512)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_DataNodeConfiguration",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_DataNodeConfiguration",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":         "cloud_essd",
							"disk_encryption":   "false",
							"spec":              "elasticsearch.r7a.xlarge",
							"disk":              "461",
							"performance_level": "PL2",
							"amount":            "3",
						},
					},
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11512 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11512(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case Update_ClientNodeConfiguration 11511
func TestAccAliCloudElasticsearchInstance_basic11511(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11511)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11511)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_ClientNodeConfiguration",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_ClientNodeConfiguration",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
					"client_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_efficiency",
							"amount":    "3",
							"spec":      "elasticsearch.sn2ne.large",
							"disk":      "20",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11511 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11511(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case Update_WarmNodeConfiguration 11510
func TestAccAliCloudElasticsearchInstance_basic11510(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11510)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11510)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_WarmNodeConfiguration",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_WarmNodeConfiguration",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
					"warm_node_configuration": []map[string]interface{}{
						{
							"disk_type":       "cloud_efficiency",
							"disk_encryption": "true",
							"amount":          "3",
							"spec":            "elasticsearch.sn1ne.large",
							"disk":            "500",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11510 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11510(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case CreateInstance_ Master-EsConfig-Warm-ClientNode 11470
func TestAccAliCloudElasticsearchInstance_basic11470(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11470)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11470)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count": "1",
					"master_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_essd",
							"amount":    "3",
							"spec":      "elasticsearch.sn1ne.large.new",
							"disk":      "20",
						},
					},
					"description": "CreateInstance_ Master-EsConfig-Warm-ClientNode",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.n4.small",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultAislbL.id}",
					"warm_node_configuration": []map[string]interface{}{
						{
							"disk_type":       "cloud_efficiency",
							"disk_encryption": "true",
							"amount":          "2",
							"spec":            "elasticsearch.sn1ne.xlarge",
							"disk":            "501",
						},
					},
					"client_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_efficiency",
							"amount":    "2",
							"spec":      "elasticsearch.sn1ne.large",
							"disk":      "20",
						},
					},
					"instance_category": "x-pack",
					"setting_config": map[string]interface{}{
						"\"action.destructive_requires_name\"": "true",
						"\"xpack.watcher.enabled\"":            "false",
						"\"xpack.security.audit.enabled\"":     "false",
						"\"action.auto_create_index\"":         "+.*,-*",
					},
					"version":  "7.10.0_with_X-Pack",
					"password": "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":         "cloud_essd",
							"disk_encryption":   "true",
							"spec":              "elasticsearch.sn1ne.large.new",
							"disk":              "20",
							"performance_level": "PL1",
							"amount":            "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":        "1",
						"description":       "CreateInstance_ Master-EsConfig-Warm-ClientNode",
						"payment_type":      "PayAsYouGo",
						"instance_category": "x-pack",
						"version":           "7.10.0_with_X-Pack",
						"password":          "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11470 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11470(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case Update_MasterConfiguration 11509
func TestAccAliCloudElasticsearchInstance_basic11509(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11509)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11509)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "Update_MasterConfiguration",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"version":           "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
					"password":          "TerraformAdmin@123!",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "Update_MasterConfiguration",
						"resource_group_id": acctest.CHECKSET,
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "PayAsYouGo",
						"password":          "TerraformAdmin@123!",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_action_type": "UPGRADE",
					"master_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_essd",
							"amount":    "3",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11509 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11509(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 预付费转自动续费 11529
func TestAccAliCloudElasticsearchInstance_basic11529(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11529)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11529)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":  "预付费转自动续费",
					"renew_status": "ManualRenewal",
					"version":      "7.10.0_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "Subscription",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":       "cloud_essd",
							"disk_encryption": "false",
							"spec":            "elasticsearch.sn1ne.2xlarge.new",
							"disk":            "150",
							"amount":          "3",
						},
					},
					"password":          "Admain@123",
					"period":            "1",
					"vswitch_id":        "${alicloud_vswitch.defaultmJ42pm.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "预付费转自动续费",
						"renew_status":      "ManualRenewal",
						"version":           "7.10.0_with_X-Pack",
						"payment_type":      "Subscription",
						"password":          "Admain@123",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renew_status":          "AutoRenewal",
					"auto_renew_duration":   "1",
					"order_action_type":     "UPGRADE",
					"renewal_duration_unit": "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renew_status":          "AutoRenewal",
						"auto_renew_duration":   "1",
						"order_action_type":     "UPGRADE",
						"renewal_duration_unit": "M",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":          "PayAsYouGo",
						"renew_status":          acctest.REMOVEKEY,
						"auto_renew_duration":   acctest.REMOVEKEY,
						"renewal_duration_unit": acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy", "period", "renew_status", "auto_renew_duration", "renewal_duration_unit"},
			},
		},
	})
}

func TestAccAliCloudElasticsearchInstance_basic11529_intl(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11529)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11529)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":  "预付费转自动续费",
					"renew_status": "ManualRenewal",
					"version":      "8.13.4_with_X-Pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "Subscription",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":       "cloud_essd",
							"disk_encryption": "false",
							"spec":            "elasticsearch.sn1ne.large",
							"disk":            "20",
							"amount":          "2",
						},
					},
					"password":          "Admain@123",
					"period":            "1",
					"vswitch_id":        "${alicloud_vswitch.defaultmJ42pm.id}",
					"instance_category": "x-pack",
					"zone_count":        "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "预付费转自动续费",
						"renew_status":      "ManualRenewal",
						"version":           "8.13.4_with_X-Pack",
						"payment_type":      "Subscription",
						"password":          "Admain@123",
						"instance_category": "x-pack",
						"zone_count":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renew_status":          "AutoRenewal",
					"auto_renew_duration":   "1",
					"order_action_type":     "UPGRADE",
					"renewal_duration_unit": "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renew_status":          "AutoRenewal",
						"auto_renew_duration":   "1",
						"order_action_type":     "UPGRADE",
						"renewal_duration_unit": "M",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":          "PayAsYouGo",
						"renew_status":          acctest.REMOVEKEY,
						"auto_renew_duration":   acctest.REMOVEKEY,
						"renewal_duration_unit": acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy", "period", "renew_status", "auto_renew_duration", "renewal_duration_unit"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11529 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11529(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultdZWzwG" {
  is_default  = false
  description = "es-instance-case"
  cidr_block  = "10.0.10.0/24"
  vpc_name    = "es-instance-case"
}

resource "alicloud_vswitch" "defaultmJ42pm" {
  description  = "tf-case"
  vpc_id       = alicloud_vpc.defaultdZWzwG.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Case 后转预再转后 11482
func TestAccAliCloudElasticsearchInstance_basic11482(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11482)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11482)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "后转预再转后",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type":      "PayAsYouGo",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbL.id}",
					"version":           "7.10.0_with_X-Pack",
					"instance_category": "x-pack",
					"password":          "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":        "1",
						"description":       "后转预再转后",
						"payment_type":      "PayAsYouGo",
						"version":           "7.10.0_with_X-Pack",
						"instance_category": "x-pack",
						"password":          "Admain@123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":      "Subscription",
					"order_action_type": "UPGRADE",
					"period":            "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":      "Subscription",
						"order_action_type": "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11482 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11482(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// Test Elasticsearch Instance. <<< Resource test cases, automatically generated.

func TestAccAliCloudElasticsearchInstance_deprecatedToNewFields(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMapDeprecatedFields)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependenceDeprecatedFields)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":          "1",
					"description":         name,
					"vswitch_id":          "${alicloud_vswitch.default.id}",
					"version":             "7.10.0_with_X-Pack",
					"instance_category":   "x-pack",
					"password":            "Admain@123",
					"payment_type":        "PayAsYouGo",
					"data_node_spec":      "elasticsearch.sn1ne.large.new",
					"data_node_amount":    "2",
					"data_node_disk_size": "20",
					"data_node_disk_type": "cloud_ssd",
					"kibana_node_spec":    "elasticsearch.sn1ne.large",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":          "1",
						"description":         name,
						"version":             "7.10.0_with_X-Pack",
						"instance_category":   "x-pack",
						"payment_type":        "PayAsYouGo",
						"data_node_spec":      "elasticsearch.sn1ne.large.new",
						"data_node_amount":    "2",
						"data_node_disk_size": "20",
						"data_node_disk_type": "cloud_ssd",
						"kibana_node_spec":    "elasticsearch.sn1ne.large",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_node_spec":      acctest.REMOVEKEY,
					"data_node_amount":    acctest.REMOVEKEY,
					"data_node_disk_size": acctest.REMOVEKEY,
					"data_node_disk_type": acctest.REMOVEKEY,
					"kibana_node_spec":    acctest.REMOVEKEY,
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.large.new",
							"disk":      "20",
							"amount":    "2",
						},
					},
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_node_configuration.#":           "1",
						"data_node_configuration.0.disk_type": "cloud_ssd",
						"data_node_configuration.0.spec":      "elasticsearch.sn1ne.large.new",
						"data_node_configuration.0.disk":      "20",
						"data_node_configuration.0.amount":    "2",
						"data_node_spec":                      "elasticsearch.sn1ne.large.new",
						"data_node_amount":                    "2",
						"data_node_disk_size":                 "20",
						"kibana_configuration.#":              "1",
						"kibana_configuration.0.amount":       "1",
						"kibana_configuration.0.spec":         "elasticsearch.sn1ne.large",
						"kibana_configuration.0.disk":         "0",
						"kibana_node_spec":                    "elasticsearch.sn1ne.large",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "30",
							"amount":    "3",
						},
					},
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_node_configuration.#":           "1",
						"data_node_configuration.0.disk_type": "cloud_ssd",
						"data_node_configuration.0.spec":      "elasticsearch.sn1ne.xlarge.new",
						"data_node_configuration.0.disk":      "30",
						"data_node_configuration.0.amount":    "3",
						"data_node_spec":                      "elasticsearch.sn1ne.xlarge.new",
						"data_node_amount":                    "3",
						"data_node_disk_size":                 "30",
						"order_action_type":                   "UPGRADE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn2ne.large",
							"disk":   "0",
						},
					},
					"order_action_type": "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_configuration.#":        "1",
						"kibana_configuration.0.amount": "1",
						"kibana_configuration.0.spec":   "elasticsearch.sn2ne.large",
						"kibana_configuration.0.disk":   "0",
						"kibana_node_spec":              "elasticsearch.sn2ne.large",
						"order_action_type":             "UPGRADE",
					}),
				),
			},
		},
	})
}

var AlicloudElasticsearchInstanceMapDeprecatedFields = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependenceDeprecatedFields(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  description = "es-instance-deprecated-test"
  vpc_name    = var.name
  cidr_block  = "10.0.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  description  = "es-instance-deprecated-test"
  cidr_block   = "10.0.1.0/24"
  vswitch_name = var.name
}
`, name)
}

// Case resource_group_id in-place move via ResourceManager.MoveResources
func TestAccAliCloudElasticsearchInstance_resourceGroup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMapResourceGroup)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfes%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependenceResourceGroup)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create with resource_group_id and read it back.
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "ResourceGroupMove",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.n4.small",
							"disk":   "0",
						},
					},
					"payment_type":        "PayAsYouGo",
					"vswitch_id":          "${alicloud_vswitch.defaultAislbL.id}",
					"instance_category":   "x-pack",
					"protocol":            "HTTP",
					"version":             "7.10.0_with_X-Pack",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1, "resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.sn1ne.large.new",
							"disk":              "20",
							"performance_level": "PL1",
							"disk_encryption":   "true",
							"amount":            "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":        "1",
						"payment_type":      "PayAsYouGo",
						"instance_category": "x-pack",
						"protocol":          "HTTP",
						"version":           "7.10.0_with_X-Pack",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				// In-place update: move the instance to the target resource group.
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${alicloud_resource_manager_resource_group.target.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.target", "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         "YourPassword123!Update",
					"password_wo_version": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":            "YourPassword123!password",
					"password_wo":         acctest.REMOVEKEY,
					"password_wo_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":            "YourPassword123!password",
						"password_wo_version": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "password_wo", "password_wo_version", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMapResourceGroup = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependenceResourceGroup(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_resource_manager_resource_group" "target" {
  display_name        = "%s"
  resource_group_name = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-resource-group"
  vpc_name    = "es-instance-resource-group"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbL" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instance-resource-group"
}

`, name, name, name)
}

func TestAccAliCloudElasticsearchInstance_searchIndexNode(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMapSearchIndexNode)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfes%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependenceSearchIndex99)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":        "1",
					"description":       "search-index-node",
					"payment_type":      "PayAsYouGo",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbK.id}",
					"version":           "9.99",
					"password":          "Admain@123",
					"instance_category": "x-pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"search_node_configuration": []map[string]interface{}{
						{
							"amount":            "3",
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.turbo2.cae.large",
							"disk":              "200",
							"performance_level": "PL1",
						},
					},
					"index_node_configuration": []map[string]interface{}{
						{
							"amount":            "3",
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.turbo2.cae.large",
							"disk":              "200",
							"performance_level": "PL1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":                                    "1",
						"description":                                   "search-index-node",
						"payment_type":                                  "PayAsYouGo",
						"version":                                       "9.99.0_with_X-Pack",
						"instance_category":                             "x-pack",
						"kibana_configuration.0.amount":                 "1",
						"kibana_configuration.0.spec":                   "elasticsearch.sn1ne.large",
						"kibana_configuration.0.disk":                   "0",
						"search_node_configuration.0.spec":              "elasticsearch.turbo2.cae.large",
						"search_node_configuration.0.amount":            "3",
						"search_node_configuration.0.disk_type":         "cloud_essd",
						"search_node_configuration.0.disk":              "200",
						"search_node_configuration.0.performance_level": "PL1",
						"index_node_configuration.0.spec":               "elasticsearch.turbo2.cae.large",
						"index_node_configuration.0.amount":             "3",
						"index_node_configuration.0.disk_type":          "cloud_essd",
						"index_node_configuration.0.disk":               "200",
						"index_node_configuration.0.performance_level":  "PL1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":        "1",
					"description":       "search-index-node",
					"payment_type":      "PayAsYouGo",
					"vswitch_id":        "${alicloud_vswitch.defaultAislbK.id}",
					"version":           "9.99",
					"password":          "Admain@123",
					"instance_category": "x-pack",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"search_node_configuration": []map[string]interface{}{
						{
							"amount":            "4",
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.turbo2.cae.large",
							"disk":              "1024",
							"performance_level": "PL2",
						},
					},
					"index_node_configuration": []map[string]interface{}{
						{
							"amount":            "4",
							"disk_type":         "cloud_essd",
							"spec":              "elasticsearch.turbo2.cae.large",
							"disk":              "1024",
							"performance_level": "PL2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"kibana_configuration.0.amount":                 "1",
						"kibana_configuration.0.spec":                   "elasticsearch.sn1ne.large",
						"kibana_configuration.0.disk":                   "0",
						"search_node_configuration.0.spec":              "elasticsearch.turbo2.cae.large",
						"search_node_configuration.0.amount":            "4",
						"search_node_configuration.0.disk_type":         "cloud_essd",
						"search_node_configuration.0.disk":              "1024",
						"search_node_configuration.0.performance_level": "PL2",
						"index_node_configuration.0.spec":               "elasticsearch.turbo2.cae.large",
						"index_node_configuration.0.amount":             "4",
						"index_node_configuration.0.disk_type":          "cloud_essd",
						"index_node_configuration.0.disk":               "1024",
						"index_node_configuration.0.performance_level":  "PL2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy", "kibana_whitelist"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMapSearchIndexNode = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependenceSearchIndex99(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultAislbK" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-k"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}


`, name)
}

// Case 去掉密码来源后原地更新报错 11614
func TestAccAliCloudElasticsearchInstance_basic11614(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_elasticsearch_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudElasticsearchInstanceMap11614)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return essvc.NewElasticsearchServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeElasticsearchInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccelasticsearch%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudElasticsearchInstanceBasicDependence11614)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_count":  "1",
					"description": "no password in place update",
					"kibana_configuration": []map[string]interface{}{
						{
							"amount": "1",
							"spec":   "elasticsearch.sn1ne.large",
							"disk":   "0",
						},
					},
					"payment_type": "PayAsYouGo",
					"vswitch_id":   "${alicloud_vswitch.defaultGqmnfh.id}",
					"version":      "7.10.0_with_X-Pack",
					"password":     "Admain@123",
					"data_node_configuration": []map[string]interface{}{
						{
							"disk_type": "cloud_ssd",
							"spec":      "elasticsearch.sn1ne.xlarge.new",
							"disk":      "20",
							"amount":    "3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_count":   "1",
						"description":  "no password in place update",
						"payment_type": "PayAsYouGo",
						"version":      "7.10.0_with_X-Pack",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
			{
				// remove password from config and change tags in the same apply:
				// previously failed with "One of the 'password' and 'kms_encrypted_password' should be set."
				Config: testAccConfig(map[string]interface{}{
					"password": acctest.REMOVEKEY,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
			{
				// tags-only in-place update with no password source configured
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "order_action_type", "password", "update_strategy"},
			},
		},
	})
}

var AlicloudElasticsearchInstanceMap11614 = map[string]string{
	"status":        acctest.CHECKSET,
	"kibana_domain": acctest.CHECKSET,
	"domain":        acctest.CHECKSET,
	"kibana_port":   acctest.CHECKSET,
	"create_time":   acctest.CHECKSET,
	"public_port":   acctest.CHECKSET,
}

func AlicloudElasticsearchInstanceBasicDependence11614(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultLPXHTQ" {
  description = "es-instance-case"
  vpc_name    = "es-instance-case"
  dry_run     = false
  cidr_block  = "10.0.10.0/24"
  is_default  = false
}

resource "alicloud_vswitch" "defaultGqmnfh" {
  vpc_id       = alicloud_vpc.defaultLPXHTQ.id
  zone_id      = "cn-hangzhou-i"
  description  = "tf-case"
  cidr_block   = "10.0.10.0/24"
  vswitch_name = "es-instanc-case"
}

`, name)
}

// esInstanceUnitCloud is an httptest-backed mock of the two APIs the
// Subscription destroy path uses: the Elasticsearch instance API (ROA
// /openapi/instances/<id>) and BssOpenApi (RPC / with an Action form
// parameter). It exists so the destroy's rejection and retry semantics can be
// regression-tested without creating, paying for or cancelling any real order.
type esInstanceUnitCloud struct {
	mu sync.Mutex

	instanceId string

	// describeStatus is the status the Elasticsearch Describe reports for the
	// still-existing instance.
	describeStatus string
	// describeTransientUntil makes Describe answer ServiceUnavailable (an
	// envelope BSS and the instance API both use under load) until the given
	// instant, modelling a transient outage that outlasts the inner retry
	// window but clears before the release wait polls again.
	describeTransientUntil time.Time
	// disappearAfterFirstDescribe models an instance whose release is already
	// in progress: the first Describe (the one that selects the destroy
	// branch) still sees it, later Describes during the release wait do not.
	disappearAfterFirstDescribe bool
	// describeWaitThrottled answers the release-wait Describes (after the
	// refund, before the instance is gone) with an HTTP 429 RateLimit envelope
	// — a transient class the inner Describe retry does not absorb — so the
	// release wait itself must ride out the throttling window.
	describeWaitThrottled bool
	// describeReadable enriches the Describe payload with the nested
	// configuration objects the full refresh path reads without nil guards
	// (networkConfig, kibanaConfiguration, masterConfiguration, nodeSpec), so
	// the Read function can run against the mock.
	describeReadable bool
	// describePaymentType is the billing method the Describe payload reports:
	// "prepaid" routes the destroy to the subscription path, "postpaid" to the
	// pay-as-you-go path.
	describePaymentType string
	// describeGone answers every Describe with InstanceNotFound, modelling a
	// destroy on an instance that is already released.
	describeGone  bool
	describeCalls int

	// released marks the instance as gone after a successful refund, so the
	// release wait observes the disappearance instead of polling forever.
	released bool

	// billingStatus is the BSS subscription status: "Normal" routes to the
	// refund branch, "Expired" to the direct release branch.
	billingStatus string
	// billingFirstCode answers the first QueryAvailableInstances with a
	// business error envelope; empty means a normal record.
	billingFirstCode string
	// billingEmpty answers every QueryAvailableInstances with an empty
	// InstanceList (the only "not found" shape BSS ever returns).
	billingEmpty bool
	// billingReappear answers the first QueryAvailableInstances with an empty
	// list and later queries with the record, modelling BSS view lag.
	billingReappear bool
	// billingRequeryTransient answers the second QueryAvailableInstances (the
	// first re-query after an empty first list) with a SystemBusyError
	// envelope, modelling a busy window inside the re-query.
	billingRequeryTransient bool
	// billingRequeryBusy answers every re-query (after the first empty list)
	// with a SystemBusyError envelope, modelling a busy window that outlasts
	// the whole bounded re-query budget.
	billingRequeryBusy bool
	// billingRequeryCode answers the first re-query after an empty first list
	// with a non-transient business rejection, modelling a definitive query
	// refusal inside the re-query window.
	billingRequeryCode string
	billingQueries     int

	// refundFirstCode answers the first RefundInstance with a business error
	// envelope; empty means the refund succeeds.
	refundFirstCode string
	// refundProductTypes and refundHosts record each RefundInstance attempt's
	// ProductType and the host that served it, so a test can prove which
	// endpoint (the pinned endpoint cache or the international fallback) served
	// each attempt and with which commodity.
	refundProductTypes []string
	refundHosts        []string
	refundCalls        int

	// deleteResponses holds the ROA DELETE responses in order; the last one
	// repeats. deleteCalls counts every ROA DELETE.
	deleteResponses []string
	deleteCalls     int
}

func newEsInstanceUnitCloud() *esInstanceUnitCloud {
	return &esInstanceUnitCloud{
		instanceId:          "es-cn-unit-test",
		describeStatus:      "Active",
		describePaymentType: "prepaid",
		billingStatus:       "Normal",
	}
}

func (f *esInstanceUnitCloud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/openapi/instances/"):
		f.describeCalls++
		if f.describeGone {
			fmt.Fprint(w, `{"Code":"InstanceNotFound","Message":"The specified instance is not found."}`)
			return
		}
		if !f.describeTransientUntil.IsZero() && time.Now().Before(f.describeTransientUntil) {
			fmt.Fprint(w, `{"Code":"ServiceUnavailable","Message":"try again later"}`)
			return
		}
		if f.describeWaitThrottled && f.released && f.describeCalls >= 2 && f.describeCalls <= 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"Code":"RateLimit","Message":"too many requests"}`)
			return
		}
		if (f.released || f.disappearAfterFirstDescribe) && f.describeCalls > 1 {
			fmt.Fprint(w, `{"Code":"InstanceNotFound","Message":"The specified instance is not found."}`)
			return
		}
		if f.describeReadable {
			fmt.Fprintf(w, `{"Result":{"instanceId":%q,"paymentType":%q,"status":%q,"networkConfig":{},"kibanaConfiguration":{},"masterConfiguration":{},"nodeSpec":{}}}`, f.instanceId, f.describePaymentType, f.describeStatus)
			return
		}
		fmt.Fprintf(w, `{"Result":{"instanceId":%q,"paymentType":%q,"status":%q}}`, f.instanceId, f.describePaymentType, f.describeStatus)
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/openapi/instances/"):
		f.deleteCalls++
		if len(f.deleteResponses) == 0 {
			fmt.Fprint(w, `{"Code":"ReleasePrepaidInstancePermissionDenied","Message":"You cannot release a prepaid instance."}`)
			return
		}
		fmt.Fprint(w, f.deleteResponses[len(f.deleteResponses)-1])
	default:
		if err := r.ParseForm(); err != nil {
			http.Error(w, `{"Code":"InvalidParameter","Message":"parse request"}`, http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			f.billingQueries++
			if f.billingFirstCode != "" && f.billingQueries == 1 {
				fmt.Fprintf(w, `{"Code":%q,"Message":"system busy","Success":false,"RequestId":"unit"}`, f.billingFirstCode)
				return
			}
			if f.billingRequeryTransient && f.billingQueries == 2 {
				fmt.Fprint(w, `{"Code":"SystemBusyError","Message":"system busy","Success":false,"RequestId":"unit"}`)
				return
			}
			if f.billingRequeryBusy && f.billingQueries >= 2 {
				fmt.Fprint(w, `{"Code":"SystemBusyError","Message":"system busy","Success":false,"RequestId":"unit"}`)
				return
			}
			if f.billingRequeryCode != "" && f.billingQueries == 2 {
				fmt.Fprintf(w, `{"Code":%q,"Message":"the account violates the subscription query guard","Success":false,"RequestId":"unit"}`, f.billingRequeryCode)
				return
			}
			empty := f.billingEmpty || (f.billingReappear && f.billingQueries == 1)
			if empty {
				fmt.Fprint(w, `{"Success":true,"RequestId":"unit","Data":{"InstanceList":[]}}`)
				return
			}
			fmt.Fprintf(w, `{"Success":true,"RequestId":"unit","Data":{"InstanceList":[{"InstanceID":%q,"ProductType":"elasticsearchpre","Status":%q}]}}`, f.instanceId, f.billingStatus)
		case "RefundInstance":
			f.refundCalls++
			f.refundProductTypes = append(f.refundProductTypes, r.Form.Get("ProductType"))
			f.refundHosts = append(f.refundHosts, r.Host)
			if f.refundFirstCode != "" && f.refundCalls == 1 {
				fmt.Fprintf(w, `{"Code":%q,"Message":"refund rejected","Success":false,"RequestId":"unit"}`, f.refundFirstCode)
				return
			}
			f.released = true
			fmt.Fprint(w, `{"Code":"Success","Success":true,"RequestId":"unit","Data":{"HostId":"cn-hangzhou","OrderId":2100000000002}}`)
		default:
			http.Error(w, `{"Code":"InvalidParameter","Message":"unexpected action"}`, http.StatusBadRequest)
		}
	}
}

// esInstanceUnitClient builds the client the same way the repo's other
// httptest-backed unit tests do: a fake credential, the mock endpoint pinned
// for both "elasticsearch" and "bssopenapi" in the shared endpoint cache,
// NO_PROXY for the local host, and an empty SignVersion map so the v1-signed
// transports talk to the plain httptest server.
func esInstanceUnitClient(t *testing.T, serverURL string) *connectivity.AliyunClient {
	return esInstanceUnitClientWithAccountType(t, serverURL, "test")
}

// esInstanceUnitClientWithAccountType is esInstanceUnitClient with a chosen
// AccountType, so a test can model an international account — the account that
// must not take the NotApplicable refund fallback to the international
// endpoint.
func esInstanceUnitClientWithAccountType(t *testing.T, serverURL, accountType string) *connectivity.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: accountType, Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("elasticsearch", endpoint)
	endpoints.Store("bssopenapi", endpoint)
	return client
}

// newEsInstanceUnitResourceData builds the ResourceData a destroy receives:
// the instance ID of the mocked instance and the payment_type recorded in the
// state (the fallback input for a transient Describe failure).
func newEsInstanceUnitResourceData(t *testing.T, instanceId string) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, essvc.ResourceInstance().Schema, map[string]interface{}{
		"payment_type": "Subscription",
	})
	d.SetId(instanceId)
	return d
}

// TestUnitElasticsearchInstanceSubscriptionDestroyRefundRejected is the unit
// regression for the real Subscription rejection scenario: a destroy whose
// RefundInstance is rejected because the account
// still has an unpaid renewal order. The destroy must fail with the original
// rejection (an operable error that names the cause), must not fall through to
// the Elasticsearch DeleteInstance (the instance is preserved with its
// protective prepaid billing), and must keep the resource in the Terraform
// state so a later destroy can retry after the order is handled. The unpaid
// order itself is only simulated here; the real cloud-side rejection stays
// pending an authorized live verification.
func TestUnitElasticsearchInstanceSubscriptionDestroyRefundRejected(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.refundFirstCode = "ExistUnPaidOrderError"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL))
	if err == nil {
		t.Fatal("a rejected refund must fail the destroy instead of clearing the state")
	}
	if !strings.Contains(err.Error(), "ExistUnPaidOrderError") {
		t.Fatalf("the destroy error must carry the original rejection code ExistUnPaidOrderError, got %q", err.Error())
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("a rejected refund must not fall through to the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the rejected destroy must keep the instance in the state, got ID %q", d.Id())
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("expected exactly one RefundInstance attempt, got %d", cloud.refundCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyRefundStatusRejected pins the terminal
// classification of RefundInstance's ResourceStatusError: it is a domain
// business_guard rejection like ExistUnPaidOrderError, so the destroy fails
// immediately with the original code and keeps the state instead of spending
// the whole release wait on a rejection that waiting cannot resolve.
func TestUnitElasticsearchInstanceDestroyRefundStatusRejected(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.refundFirstCode = "ResourceStatusError"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL))
	if err == nil {
		t.Fatal("a ResourceStatusError refund rejection must fail the destroy immediately")
	}
	if !strings.Contains(err.Error(), "ResourceStatusError") {
		t.Fatalf("the destroy error must carry the rejection code ResourceStatusError, got %q", err.Error())
	}
	if strings.Contains(err.Error(), "cannot confirm the release") {
		t.Fatalf("a terminal rejection must fail immediately instead of exhausting the release wait, got %q", err.Error())
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("a rejected refund must not fall through to the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the rejected destroy must keep the instance in the state, got ID %q", d.Id())
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("expected exactly one RefundInstance attempt, got %d", cloud.refundCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyRequerySystemBusyRetries pins the
// re-query transient coverage: the empty-billing-record re-query must retry the
// same BSS transient envelopes (400 SystemBusyError, InternalError) as the
// first query, so a busy window inside the re-query does not fail the destroy
// before the billing record that reappears routes it to the refund branch.
func TestUnitElasticsearchInstanceDestroyRequerySystemBusyRetries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingReappear = true
	cloud.billingRequeryTransient = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	t.Cleanup(essvc.SetElasticsearchBillingRequeryForTest(600*time.Millisecond, 50*time.Millisecond))
	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient SystemBusyError during the billing re-query must be retried, got %v", err)
	}
	if cloud.billingQueries < 3 {
		t.Fatalf("expected the empty list and the transient re-query to both be retried, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("the re-queried billing record must be refunded exactly once, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the Subscription destroy must not call the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyQuerySystemBusyRetries pins the billing
// query retry on the delete path: BssOpenApi answers 400 SystemBusyError
// envelopes under load, which neither the service helper's inner NeedRetry set
// nor an unretried delete path absorbs, so the destroy fails before any
// release is attempted. The delete path retries the query itself within the
// delete budget; the second attempt returns the billing record and the refund
// proceeds.
func TestUnitElasticsearchInstanceDestroyQuerySystemBusyRetries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingFirstCode = "SystemBusyError"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient SystemBusyError on the billing query must be retried, got %v", err)
	}
	if cloud.billingQueries != 2 {
		t.Fatalf("expected the SystemBusyError to trigger exactly one billing re-query, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("expected the retried billing query to reach the refund, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the Subscription destroy must not call the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceReadBillingQuerySystemBusyRetries pins the Read
// half of the billing query retry: refreshing a Subscription instance issues
// the same QueryAvailableInstances call the delete path does, and a busy BSS
// window fails the whole refresh with the raw SystemBusyError envelope unless
// the query is retried. The refresh retries the query within a bounded
// budget, so the second attempt's record completes the read and the instance
// stays in the state.
func TestUnitElasticsearchInstanceReadBillingQuerySystemBusyRetries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.describeReadable = true
	cloud.billingFirstCode = "SystemBusyError"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Read(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient SystemBusyError on the refresh billing query must be retried, got %v", err)
	}
	if cloud.billingQueries != 2 {
		t.Fatalf("expected the SystemBusyError to trigger exactly one refresh billing re-query, got %d queries", cloud.billingQueries)
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the retried refresh must keep the instance in the state, got ID %q", d.Id())
	}
}

// TestUnitElasticsearchInstanceDestroyRefundSystemBusyRetries pins the refund
// retry: a 400 SystemBusyError envelope from RefundInstance is a transient
// BSS server fault and is retried within the delete budget instead of failing
// the destroy.
func TestUnitElasticsearchInstanceDestroyRefundSystemBusyRetries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.refundFirstCode = "SystemBusyError"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient SystemBusyError on the refund must be retried, got %v", err)
	}
	if cloud.refundCalls != 2 {
		t.Fatalf("expected the SystemBusyError to trigger exactly one refund retry, got %d refund calls", cloud.refundCalls)
	}
	if !cloud.released {
		t.Fatal("the retried refund must release the instance")
	}
}

// TestUnitElasticsearchInstanceDestroyBillingEmptyRequeries pins the
// empty-list re-query: QueryAvailableInstances never answers 404, so an empty
// InstanceList is the only "not found" shape it returns. The delete path does
// not accept the first empty list as evidence of an already-released
// subscription; it re-queries within a bounded window, and a record that
// appears (BSS view lag) routes the destroy to the refund branch.
func TestUnitElasticsearchInstanceDestroyBillingEmptyRequeries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingReappear = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	t.Cleanup(essvc.SetElasticsearchBillingRequeryForTest(600*time.Millisecond, 50*time.Millisecond))
	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("an empty billing list that later reappears must be re-queried and refunded, got %v", err)
	}
	if cloud.billingQueries < 2 {
		t.Fatalf("expected the empty billing list to be re-queried, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("the re-appeared billing record must be refunded exactly once, got %d refund calls", cloud.refundCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyBillingEmptyWaitsForRelease pins the
// other half of the empty-list handling: when the billing list stays empty
// after the bounded re-query, the destroy still waits for the instance to
// actually disappear instead of reporting success on the empty list alone. No
// refund and no direct delete may be issued for the still-listed instance.
func TestUnitElasticsearchInstanceDestroyBillingEmptyWaitsForRelease(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingEmpty = true
	// The instance's release is already in progress: the first Describe still
	// sees it, later Describes during the wait do not.
	cloud.disappearAfterFirstDescribe = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	t.Cleanup(essvc.SetElasticsearchBillingRequeryForTest(600*time.Millisecond, 50*time.Millisecond))
	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("an empty billing list with a disappearing instance must succeed after the release wait, got %v", err)
	}
	if cloud.refundCalls != 0 {
		t.Fatalf("an empty billing record must not be refunded, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("an empty billing record must not be released through DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
	// The re-query budget (600ms) bounds the query count, but the 50ms
	// jittered backoff only averages ~25ms, so an observed run makes about 25
	// queries. Anything past 200 means the re-query is no longer budget-bounded
	// (an unbounded re-query would keep querying through the whole ~10s
	// release wait).
	if cloud.billingQueries > 200 {
		t.Fatalf("the empty-list re-query must stay bounded, got %d queries", cloud.billingQueries)
	}
}

// TestUnitElasticsearchInstanceDestroyBillingRequeryBudgetExhaustedWaitsForRelease
// pins the exhausted re-query fallback: the first query reports an absent
// billing record and the bounded re-query window then runs out while BSS keeps
// answering transient SystemBusyError envelopes. The budget boundary is not a
// rejection — the first query already established the record was absent, so
// the destroy falls back to the release wait (the instance is already
// disappearing) instead of failing with a QueryAvailableInstances error.
func TestUnitElasticsearchInstanceDestroyBillingRequeryBudgetExhaustedWaitsForRelease(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingEmpty = true
	cloud.billingRequeryBusy = true
	// The instance's release is already in progress: the first Describe still
	// sees it, later Describes during the wait do not.
	cloud.disappearAfterFirstDescribe = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	t.Cleanup(essvc.SetElasticsearchBillingRequeryForTest(600*time.Millisecond, 50*time.Millisecond))
	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a busy re-query window after an absent first record must fall back to the release wait, got %v", err)
	}
	if cloud.billingQueries < 2 {
		t.Fatalf("expected the re-query to run inside the busy window, got %d billing queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 0 {
		t.Fatalf("an absent billing record must not be refunded, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("an absent billing record must not be released through DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyBillingRequeryRejectedFails pins the
// other edge of the re-query budget: only a window that ended while the
// answers were still retryable falls back to the release wait. A definitive
// business rejection inside the re-query still fails the destroy with the
// original error and keeps the instance in the state.
func TestUnitElasticsearchInstanceDestroyBillingRequeryRejectedFails(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingEmpty = true
	cloud.billingRequeryCode = "ChargeTypeViolation"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	t.Cleanup(essvc.SetElasticsearchBillingRequeryForTest(600*time.Millisecond, 50*time.Millisecond))
	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL))
	if err == nil {
		t.Fatal("a definitive re-query rejection must fail the destroy")
	}
	if !strings.Contains(err.Error(), "QueryAvailableInstances") {
		t.Fatalf("the destroy error must name the rejected query, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "ChargeTypeViolation") {
		t.Fatalf("the destroy error must carry the original rejection code, got %q", err.Error())
	}
	if cloud.refundCalls != 0 {
		t.Fatalf("a rejected re-query must not be refunded, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("a rejected re-query must not be released through DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the rejected destroy must keep the instance in the state, got ID %q", d.Id())
	}
}

// TestUnitElasticsearchInstanceDestroyExpiredReleaseRejected pins the expired
// release guard: an expired Subscription instance is released directly through
// DeleteInstance, and when that API's release guard rejects a prepaid instance
// (ReleasePrepaidInstancePermissionDenied), the destroy fails immediately with
// an operable error instead of retrying the rejection for the rest of the
// delete budget.
func TestUnitElasticsearchInstanceDestroyExpiredReleaseRejected(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingStatus = "Expired"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL))
	if err == nil {
		t.Fatal("a release-guard rejection must fail the destroy")
	}
	if !strings.Contains(err.Error(), "ReleasePrepaidInstancePermissionDenied") {
		t.Fatalf("the destroy error must name the release-guard rejection, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "cannot destroy the expired Elasticsearch Subscription instance") {
		t.Fatalf("the destroy error must explain which branch failed, got %q", err.Error())
	}
	if cloud.deleteCalls != 1 {
		t.Fatalf("the release-guard rejection must not be retried, got %d delete calls", cloud.deleteCalls)
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the rejected destroy must keep the instance in the state, got ID %q", d.Id())
	}
}

// TestUnitElasticsearchInstanceDestroyDescribeTransientFallsBackToState pins
// the state fallback gate: a Describe outage that is still transient after
// the service helper's inner retry window (a persistent ServiceUnavailable
// reported as a retry timeout) falls back to the billing method recorded in
// the state and releases through the subscription path instead of failing the
// destroy. The mock answers ServiceUnavailable for the inner window and
// reports the instance gone once the release wait polls it, so the test takes
// about a minute by construction (the inner window cannot be shortened without
// editing the generated service helper).
func TestUnitElasticsearchInstanceDestroyDescribeTransientFallsBackToState(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.describeTransientUntil = time.Now().Add(65 * time.Second)
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient Describe outage must fall back to the state's billing method, got %v", err)
	}
	if cloud.billingQueries != 1 {
		t.Fatalf("the fallback must route through the subscription billing query exactly once, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("the fallback must release through the refund exactly once, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the Subscription fallback must not call the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyDescribeTerminalErrorFails pins the
// terminal-Describe gate: only a confirmed transient Describe failure may fall
// back to the billing method recorded in the state. A definitive rejection
// (here a permission error) fails the destroy with the original error instead
// of releasing through a billing method the cloud never confirmed.
func TestUnitElasticsearchInstanceDestroyDescribeTerminalErrorFails(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/openapi/instances/") {
			fmt.Fprint(w, `{"Code":"Forbidden","Message":"not authorized to describe the instance"}`)
			return
		}
		http.Error(w, `{"Code":"InvalidParameter","Message":"unexpected request"}`, http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL))
	if err == nil {
		t.Fatal("a definitive Describe rejection must fail the destroy")
	}
	if !strings.Contains(err.Error(), "Forbidden") {
		t.Fatalf("the destroy error must carry the original Describe rejection, got %q", err.Error())
	}
	if d.Id() != cloud.instanceId {
		t.Fatalf("the failed destroy must keep the instance in the state, got ID %q", d.Id())
	}
}

// TestUnitElasticsearchInstanceDestroyReleaseWaitTransientRetries pins the
// transient tolerance across the whole destroy path: throttling that lands on
// the release-wait Describes (after the refund succeeded, before the instance
// is gone) does not fail the destroy. The mock answers those Describes with an
// HTTP 429 RateLimit envelope, a transient class the inner Describe retry does
// not absorb, so only the release-wait refresh wrapper can carry the destroy
// through the throttling window to the instance's disappearance.
func TestUnitElasticsearchInstanceDestroyReleaseWaitTransientRetries(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.describeWaitThrottled = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a transient release-wait Describe error must not fail the destroy, got %v", err)
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("the destroy must release through the refund exactly once, got %d refund calls", cloud.refundCalls)
	}
	if cloud.describeCalls < 4 {
		t.Fatalf("the release wait must ride out the throttled Describes and then observe the disappearance, got %d describe calls", cloud.describeCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the Subscription destroy must not call the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyRefundNotApplicableFallsBackToIntl pins
// the NotApplicable refund fallback: a domestic account whose first
// RefundInstance is rejected with NotApplicable retries the refund once
// against the international BSS endpoint with the international commodity
// product type, and the release succeeds through that retry. The domestic and
// international endpoints are two distinct mock servers sharing one cloud, so
// the host each attempt landed on proves the endpoint switch and the recorded
// ProductType proves the commodity switch.
func TestUnitElasticsearchInstanceDestroyRefundNotApplicableFallsBackToIntl(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.refundFirstCode = "NotApplicable"
	domestic := httptest.NewServer(cloud)
	intl := httptest.NewServer(cloud)
	t.Cleanup(func() {
		domestic.Close()
		intl.Close()
	})
	t.Cleanup(essvc.SetElasticsearchRefundIntlEndpointForTest(strings.TrimPrefix(intl.URL, "http://")))
	client := esInstanceUnitClient(t, domestic.URL)
	t.Setenv("NO_PROXY", strings.TrimPrefix(domestic.URL, "http://")+","+strings.TrimPrefix(intl.URL, "http://"))

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, client); err != nil {
		t.Fatalf("a NotApplicable refund on a domestic account must be retried on the international endpoint, got %v", err)
	}
	if cloud.refundCalls != 2 {
		t.Fatalf("expected one domestic refund attempt and one international retry, got %d refund calls", cloud.refundCalls)
	}
	domesticHost := strings.TrimPrefix(domestic.URL, "http://")
	intlHost := strings.TrimPrefix(intl.URL, "http://")
	if cloud.refundHosts[0] != domesticHost || cloud.refundHosts[1] != intlHost {
		t.Fatalf("the refund retry must switch the endpoint from %q to %q, got %v", domesticHost, intlHost, cloud.refundHosts)
	}
	if cloud.refundProductTypes[0] != "elasticsearchpre" || cloud.refundProductTypes[1] != "elasticsearchpre_intl" {
		t.Fatalf("the refund retry must switch the commodity to the international product type, got %v", cloud.refundProductTypes)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the Subscription destroy must not call the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyRefundNotApplicableIntlAccountSkipsFallback
// pins the fallback's account gate: an international account already queries
// and refunds with the international commodity, so a NotApplicable rejection
// there is a definitive failure — the destroy must fail with the original
// code instead of retrying the same endpoint a second time.
func TestUnitElasticsearchInstanceDestroyRefundNotApplicableIntlAccountSkipsFallback(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.refundFirstCode = "NotApplicable"
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	err := essvc.ResourceInstance().Delete(d, esInstanceUnitClientWithAccountType(t, server.URL, "International"))
	if err == nil {
		t.Fatal("a NotApplicable refund on an international account must fail the destroy")
	}
	if !strings.Contains(err.Error(), "NotApplicable") {
		t.Fatalf("the destroy error must carry the original rejection code NotApplicable, got %q", err.Error())
	}
	if cloud.refundCalls != 1 {
		t.Fatalf("an international account must not retry the refund, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 0 {
		t.Fatalf("the failed destroy must not fall through to the Elasticsearch DeleteInstance, got %d delete calls", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyPayAsYouGoDeletesDirectly pins the
// pay-as-you-go destroy path end to end: the Describe reports a postpaid
// instance and the destroy releases it through exactly one Elasticsearch
// DeleteInstance call — no billing query, no refund and no release wait may
// run for it.
func TestUnitElasticsearchInstanceDestroyPayAsYouGoDeletesDirectly(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.describePaymentType = "postpaid"
	cloud.deleteResponses = []string{`{"Result":{},"RequestId":"unit"}`}
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a pay-as-you-go destroy must release through DeleteInstance, got %v", err)
	}
	if cloud.deleteCalls != 1 {
		t.Fatalf("expected exactly one DeleteInstance call, got %d", cloud.deleteCalls)
	}
	if cloud.billingQueries != 0 {
		t.Fatalf("a pay-as-you-go destroy must not query the subscription billing, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 0 {
		t.Fatalf("a pay-as-you-go destroy must not refund, got %d refund calls", cloud.refundCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyExpiredReleasesDirectly pins the
// expired-release success path: a Subscription instance whose billing record
// reports Expired is released through one DeleteInstance call instead of a
// refund, because the expired commodity no longer has a refundable balance.
func TestUnitElasticsearchInstanceDestroyExpiredReleasesDirectly(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.billingStatus = "Expired"
	cloud.deleteResponses = []string{`{"Result":{},"RequestId":"unit"}`}
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("an expired Subscription destroy must release through DeleteInstance, got %v", err)
	}
	if cloud.billingQueries != 1 {
		t.Fatalf("expected exactly one billing query to select the expired branch, got %d queries", cloud.billingQueries)
	}
	if cloud.refundCalls != 0 {
		t.Fatalf("an expired Subscription destroy must not refund, got %d refund calls", cloud.refundCalls)
	}
	if cloud.deleteCalls != 1 {
		t.Fatalf("expected exactly one DeleteInstance call, got %d", cloud.deleteCalls)
	}
}

// TestUnitElasticsearchInstanceDestroyAlreadyGoneSucceeds pins the destroy of
// an already-released instance: the first Describe answers InstanceNotFound
// and the destroy succeeds without touching the billing, refund or delete
// APIs, so a retry after a completed release does not fail.
func TestUnitElasticsearchInstanceDestroyAlreadyGoneSucceeds(t *testing.T) {
	cloud := newEsInstanceUnitCloud()
	cloud.describeGone = true
	server := httptest.NewServer(cloud)
	t.Cleanup(server.Close)

	d := newEsInstanceUnitResourceData(t, cloud.instanceId)
	if err := essvc.ResourceInstance().Delete(d, esInstanceUnitClient(t, server.URL)); err != nil {
		t.Fatalf("a destroy on an already-released instance must succeed, got %v", err)
	}
	if cloud.describeCalls != 1 {
		t.Fatalf("the already-released branch must need exactly one Describe, got %d", cloud.describeCalls)
	}
	if cloud.billingQueries != 0 || cloud.refundCalls != 0 || cloud.deleteCalls != 0 {
		t.Fatalf("an already-released destroy must not call the billing, refund or delete APIs, got %d/%d/%d calls",
			cloud.billingQueries, cloud.refundCalls, cloud.deleteCalls)
	}
}
