package realtimecompute_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/realtimecompute"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A custom role requires at least one RBAC policy ID, but there is no Terraform
// data source for the RBAC policy catalog, so the policy IDs must be resolved
// out of band before the test case is built. They cannot be captured in a step's
// PreConfig: the SDK configures the provider lazily on the first apply and the
// step Config string is rendered eagerly (before any PreConfig), so a value
// captured in PreConfig would never reach the config. We therefore build a
// client from the acceptance credentials (SharedClientForRegion) and list the
// policies up front, guarded by TF_ACC so non-acceptance runs (plain `go test`,
// vet, CI compile) never touch the API.
func realtimeComputeCustomRoleTestFetchPolicyIds(t *testing.T) (string, string) {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Fatalf("failed to get AliCloud client for rbac policies: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	svc := realtimecompute.NewService(client)
	policies, err := svc.ListRbacPolicies("")
	if err != nil {
		t.Fatalf("failed to list rbac policies: %s", err)
	}
	if len(policies) < 1 {
		t.Fatalf("no rbac policies found, cannot test custom role")
	}
	policyId := fmt.Sprint(policies[0].(map[string]interface{})["policyId"])
	// deniedPolicyId defaults to a second policy; when the catalog only exposes
	// one policy, reuse it so the value rendered into the config is never empty.
	deniedPolicyId := policyId
	if len(policies) > 1 {
		deniedPolicyId = fmt.Sprint(policies[1].(map[string]interface{})["policyId"])
	}
	return policyId, deniedPolicyId
}

func TestAccAliCloudRealtimeComputeCustomRole_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_realtime_compute_custom_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRealtimeComputeCustomRoleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return realtimecompute.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeRealtimeComputeCustomRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrealtimecompute%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRealtimeComputeCustomRoleBasicDependence0)

	var policyId, deniedPolicyId string
	if os.Getenv("TF_ACC") != "" {
		policyId, deniedPolicyId = realtimeComputeCustomRoleTestFetchPolicyIds(t)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_id": "${alicloud_realtime_compute_vvp_instance.default.resource_id}",
					"namespace":   "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default",
					"role_name":   "${var.name}-role",
					"policy_ids":  []string{policyId},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_id":  acctest.CHECKSET,
						"namespace":    acctest.CHECKSET,
						"role_name":    acctest.CHECKSET,
						"policy_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}-description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"denied_policy_ids": []string{deniedPolicyId},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"denied_policy_ids.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{""},
			},
		},
	})
}

func TestAccAliCloudRealtimeComputeCustomRole_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_realtime_compute_custom_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRealtimeComputeCustomRoleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return realtimecompute.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeRealtimeComputeCustomRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrealtimecompute%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRealtimeComputeCustomRoleBasicDependence0)

	var policyId, deniedPolicyId string
	if os.Getenv("TF_ACC") != "" {
		policyId, deniedPolicyId = realtimeComputeCustomRoleTestFetchPolicyIds(t)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_id":       "${alicloud_realtime_compute_vvp_instance.default.resource_id}",
					"namespace":         "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default",
					"role_name":         "${var.name}-role",
					"description":       "${var.name}-description",
					"policy_ids":        []string{policyId},
					"denied_policy_ids": []string{deniedPolicyId},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_id":         acctest.CHECKSET,
						"namespace":           acctest.CHECKSET,
						"role_name":           acctest.CHECKSET,
						"description":         acctest.CHECKSET,
						"policy_ids.#":        "1",
						"denied_policy_ids.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{""},
			},
		},
	})
}

var AliCloudRealtimeComputeCustomRoleMap0 = map[string]string{
	"id":          acctest.CHECKSET,
	"role_id":     acctest.CHECKSET,
	"pre_defined": acctest.CHECKSET,
}

func AliCloudRealtimeComputeCustomRoleBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_oss_buckets" "default" {
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = data.alicloud_oss_buckets.default.buckets.0.name
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = [alicloud_vswitch.default.id]
  resource_spec {
    cpu       = "8"
    memory_gb = "32"
  }
  payment_type = "PayAsYouGo"
  zone_id      = alicloud_vswitch.default.zone_id
}
`, name)
}
