package elasticsearch_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/elasticsearch"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	essvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/elasticsearch"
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
