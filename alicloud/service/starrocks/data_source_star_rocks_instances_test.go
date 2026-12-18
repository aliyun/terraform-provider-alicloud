package starrocks_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/starrocks"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// starRocksInstancesCheckInit reuses the generated instance describe method so
// the data source tests verify the underlying instance is destroyed too.
func starRocksInstancesCheckInit() *acctest.ResourceCheck {
	var v map[string]interface{}
	return acctest.ResourceCheckInitWithDescribeMethod("alicloud_star_rocks_instance.default", &v, func() interface{} {
		return starrocks.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeInstance")
}

func TestAccAliCloudStarRocksInstances_basic(t *testing.T) {
	resourceId := "data.alicloud_star_rocks_instances.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccStarRocks%d", rand)
	dependence := starRocksInstancesBasicDependence(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             starRocksInstancesCheckInit().CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  ids = [alicloud_star_rocks_instance.default.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.instance_name", name),
					resource.TestCheckResourceAttr(resourceId, "instances.0.status", "running"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.package_type", "official"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.run_mode", "shared_data"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.pay_type", "postPaid"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.version", "3.3"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.encrypted", "false"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.tags.0.key", "Created"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.tags.0.value", "TF"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.vswitches.0.zone_id", "cn-hangzhou-i"),
					// kms_key_id stays unasserted on purpose: the fixture
					// instance is unencrypted, and the DescribeInstances
					// contract carries KmsKeyId only for encrypted ones.
					resource.TestCheckResourceAttrPair(resourceId, "instances.0.vswitches.0.vswitch_id", "alicloud_vswitch.default106DkE", "id"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.vswitches.0.primary"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.minor_version"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.architecture"),
					// oss_location stays unasserted on purpose, like kms_key_id
					// below: the DescribeInstances contract carries OssLocation,
					// but real responses omit the key for instances the service
					// storage-provisioned itself (ACC task 42737 check 16/33 and
					// live reads RequestId 01A2307B-B71F-55CB-907C-11FBA7B86B6A
					// both show no OssLocation), so the data source maps it to
					// an empty value instead of being unset.
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.maintainable_period"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.expire_time"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.enable_ssl"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.enable_auto_minor_version_upgrade"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.enable_multi_az"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.compute_free"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.resource_group_id"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.vpc_id"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "instances.0.running_time"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "names.0", name),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instances.0.instance_id", "alicloud_star_rocks_instance.default", "id"),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name_regex = "^${var.name}$"
  tags = {
    Created = "TF"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.instance_name", name),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name_regex = "^${var.name}$"
  tags = {
    Created = "NOT_MATCH"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name_regex = "^${var.name}$"
  status = "running"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
				),
			},
			{
				// InstanceStatus accepts several comma separated statuses, so
				// the provider-side filter must honour the same semantics.
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name_regex = "^${var.name}$"
  status = "creating,running"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name_regex = "^${var.name}$"
  status = "deleted"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "0"),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  ids = ["sr-not-exist-instance"]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.0", "sr-not-exist-instance"),
					resource.TestCheckResourceAttr(resourceId, "names.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudStarRocksInstances_name(t *testing.T) {
	resourceId := "data.alicloud_star_rocks_instances.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccStarRocks%d", rand)
	dependence := starRocksInstancesBasicDependence(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             starRocksInstancesCheckInit().CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The data block depends on the instance so the read happens
				// after it exists instead of reusing a plan-time empty result.
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name       = var.name
  depends_on = [alicloud_star_rocks_instance.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.instance_name", name),
				),
			},
			{
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  name = "tf-testAccStarRocks-not-exist"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "0"),
				),
			},
			{
				// The name filter keeps the list deterministic on a shared
				// account whose default resource group also carries instances
				// of other runs, while the resource_group_id filter is still
				// sent and applied for this step.
				Config: dependence + `
data "alicloud_star_rocks_instances" "default" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  name              = var.name
  depends_on        = [alicloud_star_rocks_instance.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "instances.0.instance_name", name),
				),
			},
		},
	})
}

// starRocksInstancesBasicDependence reuses the instance shape of the
// generated basic ACC case (TestAccAliCloudStarRocksInstance_basic11073) so
// the data source tests exercise a real listing.
func starRocksInstancesBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultB21JUD" {
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default106DkE" {
  vpc_id       = alicloud_vpc.defaultB21JUD.id
  cidr_block   = "172.16.1.0/24"
  vswitch_name = "sr-test"
  zone_id      = "cn-hangzhou-i"
}

resource "alicloud_star_rocks_instance" "default" {
  instance_name = var.name
  auto_renew    = "false"
  frontend_node_groups {
    cu                        = 8
    storage_size              = 100
    resident_node_number      = 3
    storage_performance_level = "pl1"
    spec_type                 = "standard"
    disk_number               = 1
    zone_id                   = "cn-hangzhou-i"
  }
  vswitches {
    vswitch_id = alicloud_vswitch.default106DkE.id
    zone_id    = "cn-hangzhou-i"
  }
  backend_node_groups {
    cu                        = 8
    storage_size              = 200
    resident_node_number      = 3
    disk_number               = 1
    storage_performance_level = "pl1"
    spec_type                 = "standard"
    zone_id                   = "cn-hangzhou-i"
  }
  cluster_zone_id         = "cn-hangzhou-i"
  duration                = "1"
  pay_type                = "postPaid"
  vpc_id                  = alicloud_vpc.defaultB21JUD.id
  version                 = "3.3"
  run_mode                = "shared_data"
  package_type            = "official"
  admin_password          = "1qaz@QAZ"
  oss_accessing_role_name = "AliyunEMRStarRocksAccessingOSSRole"
  pricing_cycle           = "Month"
  encrypted               = "false"
  resource_group_id       = data.alicloud_resource_manager_resource_groups.default.ids.0
  tags = {
    Created = "TF"
  }
}
`, name)
}
