// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package apig_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Policy. >>> Resource test cases, automatically generated.
// Case policy_crud_test_0 13010
func TestAccAliCloudApigPolicy_basic13010(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap13010)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence13010)
	workingDir := t.TempDir()
	policyId := ""
	policyDeleted := false
	// The persisted import below removes the policy from the state before
	// importing, and the teardown step at the end deletes it through the v1
	// DetachAndDeletePolicy API on purpose: the imported state carries no
	// attach fields, so a state-driven destroy picks the standalone v2 delete,
	// which the service answers with 409 Conflict.PolicyAttachmentExist while
	// the mount of the create-and-attach creation still exists. When a step
	// fails before that teardown ran, the policy is managed by no usable
	// state any more and the regular destroy either skips it or fails on the
	// same 409: delete it directly in that case so the test does not leak it.
	t.Cleanup(func() {
		if policyId == "" || policyDeleted {
			return
		}
		if err := testAccDeleteApigAttachedPolicy(policyId, acctest.Provider.Meta()); err != nil {
			t.Errorf("delete APIG Policy %s after test failure: %s", policyId, err)
		}
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		WorkingDir:        workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route.route_id}"},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"environment_id":       "${alicloud_apig_gateway.policy_gateway.environments.0.environment_id}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"environment_id":        acctest.CHECKSET,
						"policy_class_name":     "RateLimit",
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayRoute",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"unit\\\":\\\"Minute\\\",\\\"limit\\\":1000,\\\"responseStatusCode\\\":429}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
				// ImportStatePersist keeps the state the import generated as
				// the state the next step starts from. Without it the testing
				// framework discards the imported state at the end of the step
				// (terraform-plugin-testing v1.16.0 semantics), and the
				// post-import update below would run against the pre-import
				// state, where the attach fields are still populated and the
				// v1 update path keeps being exercised.
				ImportStatePersist: true,
				// The persisted import runs `terraform import` in the test
				// case working directory, whose state still manages the
				// policy created by the steps above; the CLI refuses to
				// import an address the state already manages. Remove the
				// state entry first: the ID callback runs after the framework
				// captured the state the ImportStateVerify above compares
				// against, and before the CLI import, so freeing the address
				// here keeps the verification meaningful.
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					resourceState, ok := state.RootModule().Resources[resourceId]
					if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
						return "", fmt.Errorf("APIG Policy %s is missing from the pre-import state", resourceId)
					}
					policyId = resourceState.Primary.ID
					if err := testAccRemoveApigPolicyFromState(workingDir); err != nil {
						return "", err
					}
					return policyId, nil
				},
			},
			// Post-import update regression (GitHub issue 11628): the import
			// above persisted the imported state, which carries no attach
			// fields — GetPolicy returns the policy itself only — while the
			// configuration still declares them. Listing the ForceNew attach
			// fields in lifecycle.ignore_changes keeps the plan an in-place
			// update, and the update then goes through the v2 UpdatePolicy
			// API (name and config only) instead of sending a v1 update with
			// an empty attachResourceType, which the service rejects with 400
			// "attachResourceType is invalid". The attach fields must stay
			// absent from the state after the apply: ignore_changes pins them
			// to the prior (null) values and the read does not return them.
			{
				Config: testAccApigPolicyPostImportUpdateConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": acctest.NOSET,
						"policy_config":         acctest.CHECKSET,
						"environment_id":        acctest.NOSET,
						"policy_class_name":     "RateLimit",
						"policy_name":           name + "_imported",
						"gateway_id":            acctest.NOSET,
						"attach_resource_type":  acctest.NOSET,
					}),
				),
			},
			// The post-import update state must round-trip through the import
			// again: the state carries only what GetPolicy returns, so the
			// attach fields stay absent and the name and config verify without
			// an ignore list.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Teardown: the imported state carries no attach fields, so the
			// state-driven destroy would pick the standalone v2 delete and
			// fail with 409 Conflict.PolicyAttachmentExist while the mount of
			// the create-and-attach creation still exists. Delete the policy
			// through the v1 DetachAndDeletePolicy API — the family the
			// pre-import state recorded — and drop it from the state, so the
			// destroy tears the dependency chain down and the policy leaves
			// the way the pre-import state would have removed it.
			{
				Config: testAccApigPolicyPostImportUpdateConfig(name),
				// Dropping the policy from the state below makes the post-apply
				// non-refresh plan of the step report a create for it, so the
				// framework's empty-plan assertion is waived for this teardown.
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						if err := testAccDeleteApigAttachedPolicy(policyId, acctest.Provider.Meta()); err != nil {
							return err
						}
						policyDeleted = true
						return testAccRemoveApigPolicyFromState(workingDir)
					},
				),
			},
		},
	})
}

var AlicloudApigPolicyMap13010 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence13010(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "policy_svc" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.policy_gateway.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "policy_api" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy test httpapi"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "policy_route" {
  route_name  = "${var.name}route"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/policy-path"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}


`, name)
}

// testAccApigPolicyPostImportUpdateConfig reproduces the GitHub issue 11628
// flow: the policy was created in the create-and-attach mode and imported
// with ImportStatePersist, so the state carries no attach fields while the
// configuration still declares them. Listing the ForceNew attach fields in
// lifecycle.ignore_changes keeps the plan an in-place update, and the changed
// policy_config and policy_name must apply through the v2 UpdatePolicy API
// (name and config only) instead of failing with 400 "attachResourceType is
// invalid". The lifecycle block is written as raw HCL because the acctest
// config builder cannot emit one.
func testAccApigPolicyPostImportUpdateConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "%s_imported"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Hour\",\"limit\":10000,\"responseStatusCode\":429}"

  lifecycle {
    ignore_changes = [gateway_id, environment_id, attach_resource_type, attach_resource_ids]
  }

  gateway_id           = alicloud_apig_gateway.policy_gateway.id
  environment_id       = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  attach_resource_type = "GatewayRoute"
  attach_resource_ids  = [alicloud_apig_route.policy_route.route_id]
}
`, AlicloudApigPolicyBasicDependence13010(name), name)
}

// testAccDeleteApigAttachedPolicy deletes the policy through the v1
// DetachAndDeletePolicy API. The delete request body is empty and only the
// API family differs between the modes, so the ResourceData carries just the
// attach fields that make policyAttachMode true; their values are never sent.
func testAccDeleteApigAttachedPolicy(policyId string, meta interface{}) error {
	policyResource := apig.ResourcePolicy()
	policyData := policyResource.Data(nil)
	policyData.SetId(policyId)
	if err := policyData.Set("attach_resource_type", "GatewayRoute"); err != nil {
		return err
	}
	if err := policyData.Set("attach_resource_ids", []interface{}{policyId}); err != nil {
		return err
	}
	return policyResource.Delete(policyData, meta)
}

// testAccRemoveApigPolicyFromState removes the alicloud_apig_policy.default
// entry from the test case working directory state file. The persistent steps
// of a test case all share one work* directory under the TestCase WorkingDir,
// and the steps before the persisted import left the policy in that state;
// `terraform import` refuses an address the state already manages, so the
// entry must go before the import can take the address over.
func testAccRemoveApigPolicyFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate APIG Policy test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one APIG Policy test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read APIG Policy test state: %w", err)
	}

	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode APIG Policy test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode APIG Policy test state resources: %w", err)
	}

	remaining := make([]json.RawMessage, 0, len(resources))
	removed := 0
	for _, rawResource := range resources {
		var resource struct {
			Mode string `json:"mode"`
			Type string `json:"type"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode APIG Policy test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_apig_policy" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_apig_policy.default state entry, got %d", removed)
	}

	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode APIG Policy test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode APIG Policy test state: %w", err)
	}
	return testAccReplaceApigPolicyState(statePath, updatedState)
}

// testAccReplaceApigPolicyState writes the updated state file in place,
// preserving the original file mode (same replacement the SLB Rule
// persisted-import test performs).
func testAccReplaceApigPolicyState(statePath string, updatedState []byte) error {
	stateInfo, err := os.Stat(statePath)
	if err != nil {
		return fmt.Errorf("stat APIG Policy test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(statePath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary APIG Policy test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary APIG Policy test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary APIG Policy test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary APIG Policy test state: %w", err)
	}
	return os.Rename(temporaryStatePath, statePath)
}

// Case test-policy-service 9256
func TestAccAliCloudApigPolicy_basic9256(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap9256)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence9256)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
					"environment_id":       "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
						"environment_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"bbbb\\\",\\\"enable\\\":false}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
			},
		},
	})
}

var AlicloudApigPolicyMap9256 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence9256(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultvpc" {
        cidr_block = "192.168.0.0/16"
        vpc_name = "zhenyuan-test"
}

resource "alicloud_vswitch" "defaultvswitch" {
        vpc_id = "${alicloud_vpc.defaultvpc.id}"
        zone_id = "cn-hangzhou-b"
        cidr_block = "192.168.15.0/24"
        vswitch_name = "zhenyuan-test"
}

resource "alicloud_apig_gateway" "defaultgateway" {
            network_access_config  {
                type = "Intranet"
        }
            vswitch  {
                vswitch_id = "${alicloud_vswitch.defaultvswitch.id}"
        }
            zone_config  {
                select_option = "Auto"
        }
            vpc  {
                vpc_id = "${alicloud_vpc.defaultvpc.id}"
        }
        payment_type = "PayAsYouGo"
        gateway_name = "test"
        spec = "apigw.small.x1"
}


resource "alicloud_apig_service" "defaultservice" {
                        addresses = [            "httpbin.org:8080"         ]
            service_name = "zhenyuan-test-1787970491"
        source_type = "DNS"
        gateway_id = "${alicloud_apig_gateway.defaultgateway.id}"
}


`, name)
}

// Case test-policy-service 7105
func TestAccAliCloudApigPolicy_basic7105(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap7105)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence7105)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
					"environment_id":       "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
						"environment_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"bbbb\\\",\\\"enable\\\":false}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
			},
		},
	})
}

var AlicloudApigPolicyMap7105 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence7105(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultvpc" {
        cidr_block = "192.168.0.0/16"
        vpc_name = "zhenyuan-test"
}

resource "alicloud_vswitch" "defaultvswitch" {
        vpc_id = "${alicloud_vpc.defaultvpc.id}"
        zone_id = "cn-hangzhou-b"
        cidr_block = "192.168.15.0/24"
        vswitch_name = "zhenyuan-test"
}

resource "alicloud_apig_gateway" "defaultgateway" {
            network_access_config  {
                type = "Intranet"
        }
            vswitch  {
                vswitch_id = "${alicloud_vswitch.defaultvswitch.id}"
        }
            zone_config  {
                select_option = "Auto"
        }
            vpc  {
                vpc_id = "${alicloud_vpc.defaultvpc.id}"
        }
        payment_type = "PayAsYouGo"
        gateway_name = "test"
        spec = "apigw.small.x1"
}


resource "alicloud_apig_service" "defaultservice" {
                        addresses = [            "httpbin.org:8080"         ]
            service_name = "zhenyuan-test-1787970497"
        source_type = "DNS"
        gateway_id = "${alicloud_apig_gateway.defaultgateway.id}"
}


`, name)
}

// Convergent member-order coverage for policy.attach_resource_ids.
// Each step reorders exactly one TypeList over the same resource; the
// post-apply plan must stay empty.
func TestAccAliCloudApigPolicy_memberOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMapMemberOrder)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependenceMemberOrder)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route_1.route_id}",
						"${alicloud_apig_route.policy_route_2.route_id}",
					},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"environment_id":       "${alicloud_apig_gateway.policy_gateway.environments.0.environment_id}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route_2.route_id}",
						"${alicloud_apig_route.policy_route_1.route_id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "2",
					}),
				),
			},
		},
	})
}

var AlicloudApigPolicyMapMemberOrder = map[string]string{}

func AlicloudApigPolicyBasicDependenceMemberOrder(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "policy_svc" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.policy_gateway.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "policy_api" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy member-order httpapi"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "policy_route_1" {
  route_name  = "${var.name}route1"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/p1"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}

resource "alicloud_apig_route" "policy_route_2" {
  route_name  = "${var.name}route2"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/p2"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}

`, name)
}

// Standalone policy coverage: the policy is created without the attach
// fields (v2 CreatePolicy), mounted by alicloud_apig_policy_attachment
// resources, updated in place through the v2 UpdatePolicy API, and imported
// back with a plan-clean state. Dropping one attachment must leave the
// policy and the other attachment untouched, and importing either resource
// must not adopt the mounts the other one manages.
func TestAccAliCloudApigPolicyStandalone(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            "alicloud_apig_policy.default",
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigStandalonePolicyDestroy,
		Steps: []resource.TestStep{
			// A standalone policy cannot be created without a name: the v2
			// CreatePolicy body requires name, so the plan must reject the
			// configuration instead of letting apply send a request the
			// service answers with 400.
			{
				Config: testAccApigStandalonePolicyNoNameConfig(),
				ExpectError: regexp.MustCompile(
					`'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted`),
			},
			{
				Config: testAccApigStandalonePolicyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_class_name", "RateLimit"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "policy_class_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.second", "id"),
				),
			},
			// Update the policy in place through the v2 UpdatePolicy API while
			// dropping the second attachment: the policy and the first
			// attachment must survive untouched.
			{
				Config: testAccApigStandalonePolicyUpdateConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy_update"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "policy_class_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
					resource.TestCheckResourceAttrPair("alicloud_apig_policy_attachment.first", "policy_id", "alicloud_apig_policy.default", "id"),
				),
			},
			// The name cannot be removed from an existing standalone policy
			// either: the v2 UpdatePolicy body requires name, so removing it
			// is rejected at plan time instead of sending an empty name.
			{
				Config: testAccApigStandalonePolicyUpdateNoNameConfig(name),
				ExpectError: regexp.MustCompile(
					`'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted`),
			},
			// Importing the policy must verify against the full config: the
			// state carries only what GetPolicy returns, so the import never
			// adopts the mounts the attachments manage.
			{
				ResourceName:      "alicloud_apig_policy.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_apig_policy_attachment.first",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckApigStandalonePolicyDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := apig.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_policy" {
			continue
		}

		if _, err := service.DescribeApigPolicy(rs.Primary.ID); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("CheckDestroy (DescribeApigPolicy %s): %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("policy %s still exists", rs.Primary.ID)
	}
	return nil
}

// testAccApigStandalonePolicyChain builds the dependency chain without the
// policy and its attachments: gateway (provides the environment) and two
// HTTP APIs the policy gets mounted on.
func testAccApigStandalonePolicyChain(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "standalone policy test http api"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_http_api" "second" {
  http_api_name = "${var.name}api2"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "standalone policy test second http api"
  base_path     = "/${var.name}2"
}

`, name)
}

// testAccApigStandalonePolicyConfig creates the policy without the attach
// fields and mounts it on both HTTP APIs through two attachments.
func testAccApigStandalonePolicyConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}

resource "alicloud_apig_policy_attachment" "second" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.second.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// testAccApigStandalonePolicyUpdateConfig updates the policy name and config
// in place and keeps only the first attachment.
func testAccApigStandalonePolicyUpdateConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy_update"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Minute\",\"limit\":1000,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// testAccApigStandalonePolicyNoNameConfig is a standalone policy without
// policy_name: the plan must reject it, because the v2 CreatePolicy body
// requires name and apply must not send a nameless request.
func testAccApigStandalonePolicyNoNameConfig() string {
	return `
resource "alicloud_apig_policy" "default" {
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
}
`
}

// testAccApigStandalonePolicyUpdateNoNameConfig is the update config without
// policy_name: the v2 UpdatePolicy body requires name, so removing the name
// from an existing standalone policy must be rejected at plan time instead of
// sending an empty name.
func testAccApigStandalonePolicyUpdateNoNameConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Minute\",\"limit\":1000,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// Test Apig Policy. <<< Resource test cases, automatically generated.
