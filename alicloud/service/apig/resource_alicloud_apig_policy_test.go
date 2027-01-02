// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package apig_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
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
	// The persisted import below removes the policy from the state before
	// importing; when a step fails before the imported state is written back,
	// the policy is managed by no usable state any more, so delete it directly
	// to keep the test from leaking it.
	t.Cleanup(func() {
		if policyId == "" {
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
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
				ImportStatePersist:      true,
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
			// The imported state carries the attachment fields backfilled from
			// ListPolicies(withAttachments); a configuration that omits them
			// plans nothing, as the attributes are computed.
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"unit\\\":\\\"Minute\\\",\\\"limit\\\":1000,\\\"responseStatusCode\\\":429}",
					"policy_name":   name + "_update",
				}),
				PlanOnly: true,
			},
			// The imported state carries the four attachment fields backfilled
			// from the listed attachments, so declaring the same values plans no
			// change at all: the replacement this defect originally produced
			// must not appear even with the attach pair declared.
			{
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route.route_id}"},
					"policy_config":        "{\\\"unit\\\":\\\"Minute\\\",\\\"limit\\\":1000,\\\"responseStatusCode\\\":429}",
					"environment_id":       "${alicloud_apig_gateway.policy_gateway.environments.0.environment_id}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name + "_update",
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				PlanOnly: true,
			},
			// Post-import update regression (GitHub issue 11628): the persisted
			// import backfills the attach fields, so a configuration that keeps
			// declaring them plans an in-place update instead of a replacement,
			// and the changed name and config apply through the v1 update path.
			{
				Config: testAccApigPolicyPostImportUpdateConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"environment_id":        acctest.CHECKSET,
						"policy_class_name":     "RateLimit",
						"policy_name":           name + "_imported",
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayRoute",
					}),
				),
			},
			// The state the post-import update produced round-trips through the
			// import again: the imported state equals it, backfilled attachment
			// fields included.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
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

# Create the network fixtures instead of reading the shared
# "default-NODELETING" VPC, which is absent from some test accounts and
# broke the pre-apply plan.
resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = "${var.name}-vpc"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-b"
  cidr_block   = "192.168.15.0/24"
  vswitch_name = "${var.name}-vsw"
}

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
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
// post-import update flow on the imported state: the import backfills the
// attach fields, so a configuration that keeps declaring the same values plans
// an in-place update, and the changed policy_config and policy_name apply
// through the v1 UpdateAndAttachPolicy API.
func testAccApigPolicyPostImportUpdateConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "%s_imported"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Hour\",\"limit\":10000,\"responseStatusCode\":429}"

  gateway_id           = alicloud_apig_gateway.policy_gateway.id
  environment_id       = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  attach_resource_type = "GatewayRoute"
  attach_resource_ids  = [alicloud_apig_route.policy_route.route_id]
}
`, AlicloudApigPolicyBasicDependence13010(name), name)
}

// testAccDeleteApigAttachedPolicy deletes the policy through the v1
// DetachAndDeletePolicy API directly: the cleanup runs outside a Terraform
// destroy, so no raw configuration is available for the resource delete to
// route through that family.
func testAccDeleteApigAttachedPolicy(policyId string, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := fmt.Sprintf("/v1/policies/%s", policyId)
	_, err := client.RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, true)
	if err != nil && errs.NotFoundError(err) {
		return nil
	}
	return err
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
				// A GatewayService attachment is environment-independent (the
				// API reports the literal "*" for it), so environment_id stays
				// out of the configuration here; configuring it would only be
				// echoed back by the "*" contract never verified on import.
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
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
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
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
				// Same "*" contract as basic9256: a GatewayService attachment
				// is environment-independent, so environment_id stays out of
				// the configuration and import verifies every attachment field.
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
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
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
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

// The schema contract marks gateway_id and environment_id optional, so a
// config that omits environment_id must still apply and converge; the
// service rejects an empty gatewayId on create despite the optional schema
// contract, so gateway_id stays in the config and only environment_id
// exercises the Optional+Computed path. Read backfills the attachment fields
// into the state without producing a plan diff.
func TestAccAliCloudApigPolicy_minimalAttach(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMapMinimalAttach)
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
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
			{
				// The update body now carries the backfilled gateway_id from
				// state; changing only policy_name keeps the omitted-field
				// shape across the update path.
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"bbbb\\\",\\\"enable\\\":false}",
					"policy_name":          name + "_update",
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
		},
	})
}

var AlicloudApigPolicyMapMinimalAttach = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

// GatewayRoute mounts are environment-scoped: omitting environment_id on
// create lets the server assign one, and the destroy must still detach the
// owned mount instead of refusing it as foreign.
func TestAccAliCloudApigPolicy_omittedEnvironmentAttach(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMapMinimalAttach)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence13010)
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
						"${alicloud_apig_route.policy_route.route_id}"},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "attach_resource_type", "GatewayRoute"),
					resource.TestCheckResourceAttr(resourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "gateway_id"),
					resource.TestCheckResourceAttrSet(resourceId, "environment_id"),
					resource.TestCheckResourceAttrSet(resourceId, "attach_owned_gateway_id"),
					resource.TestCheckResourceAttrSet(resourceId, "attach_owned_environment_id"),
					resource.TestCheckResourceAttr(resourceId, "attach_managed", "managed"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route.route_id}"},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				PlanOnly: true,
			},
		},
	})
}

// Out-of-band drift coverage for the None branch: after DeletePolicyAttachment
// the policy still exists, so the plain ListPolicies returns it while the
// withAttachments enumeration no longer lists it. Read must treat that as
// positive evidence of absence and converge the ForceNew attachment fields to
// the remote, so the next plan surfaces the drift as the replacement that
// re-attaching actually requires — instead of keeping stale state values. The
// replacement check also pins the withAttachments filter semantics the None
// evidence relies on: if the server ever stopped filtering unattached policies
// out of the withAttachments variant, Read would resolve Unknown, keep the
// state and skip the replacement.
func TestAccAliCloudApigPolicy_detachDrift(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMapDetachDrift)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence7105)
	policyId := ""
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
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						policyId = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
			{
				// Detach the policy out of band before the refresh of this
				// apply: the drifted state must plan a ForceNew replacement
				// (the cleared attachment fields no longer match the
				// configuration), and the replacement must re-attach.
				PreConfig: func() {
					detachApigPolicyAttachment(t, policyId)
				},
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
					}),
					// The replacement must actually have happened: keeping
					// the stale values (Unknown) would leave the original
					// policy in place with no plan diff.
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value == policyId {
							return fmt.Errorf("expected a replacement after the out-of-band detach, but the policy id %s is unchanged", value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
		},
	})
}

var AlicloudApigPolicyMapDetachDrift = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

// detachApigPolicyAttachment removes the policy's attachment out of band via
// DeletePolicyAttachment and waits until the attachment is no longer readable,
// so the next refresh observes the policy as existing without attachments.
func detachApigPolicyAttachment(t *testing.T, policyId string) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := apig.NewService(client)

	deadline := time.Now().Add(5 * time.Minute)
	attachmentId := ""
	for attachmentId == "" && time.Now().Before(deadline) {
		attachments, _, err := service.DescribeApigPolicyAttachments(policyId)
		if err == nil && len(attachments) > 0 {
			if attachment, ok := attachments[0].(map[string]interface{}); ok {
				if id, ok := attachment["policyAttachmentId"].(string); ok && id != "" {
					attachmentId = id
				}
			}
		}
		if attachmentId == "" {
			time.Sleep(10 * time.Second)
		}
	}
	if attachmentId == "" {
		t.Fatalf("no readable attachment found for policy %s before the detach", policyId)
	}

	action := fmt.Sprintf("/v1/policy-attachments/%s", attachmentId)
	if _, err := client.RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, true); err != nil {
		t.Fatalf("deleting the attachment %s of policy %s failed: %v", attachmentId, policyId, err)
	}

	// Wait for the detach to be observable before handing control back to the
	// refresh: GetPolicyAttachment stops returning the entry.
	for time.Now().Before(deadline) {
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			return
		}
		if _, gerr := jsonpath.Get("$.data.policyAttachmentId", response); gerr != nil {
			return
		}
		time.Sleep(10 * time.Second)
	}
	t.Fatalf("the attachment %s of policy %s is still readable after the detach", attachmentId, policyId)
}

// Convergent member-order coverage for policy.attach_resource_ids.
// Each step reorders exactly one TypeList over the same resource; the
// post-apply plan must stay empty and the policy must not be replaced.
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
	policyId := ""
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
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						policyId = value
						return nil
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
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if policyId != "" && value != policyId {
							return fmt.Errorf("reordering attach_resource_ids replaced the policy: got %s, want %s", value, policyId)
						}
						return nil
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

# Create the network fixtures instead of reading the shared
# "default-NODELETING" VPC, which is absent from some test accounts and
# broke the pre-apply plan.
resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = "${var.name}-vpc"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-b"
  cidr_block   = "192.168.15.0/24"
  vswitch_name = "${var.name}-vsw"
}

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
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
// policy and the other attachment untouched; importing the policy backfills
// its computed attachment state from the mounts those resources manage, and
// importing an attachment must not adopt mounts it does not declare.
func TestAccAliCloudApigPolicyStandalone(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	workingDir := t.TempDir()
	policyId := ""
	firstAttachmentId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		// No IDRefreshName: an ID-only refresh now backfills the attachment
		// fields from the mounts the alicloud_apig_policy_attachment resources
		// manage, so the refreshed state intentionally differs from the
		// standalone configuration state. The import and post-import plan steps
		// below cover the no-replacement contract instead.
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigStandalonePolicyDestroy,
		WorkingDir:               workingDir,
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
			// Declaring only one of the attach fields must be rejected at
			// plan time: the schema's RequiredWith still applies to the
			// computed fields because the validator only inspects declared
			// keys.
			{
				Config:      testAccApigStandalonePolicyOneSidedAttachConfig(name),
				ExpectError: regexp.MustCompile(`must be specified`),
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
					resource.TestCheckResourceAttrWith("alicloud_apig_policy.default", "id", func(value string) error {
						policyId = value
						return nil
					}),
					resource.TestCheckResourceAttrWith("alicloud_apig_policy_attachment.first", "id", func(value string) error {
						firstAttachmentId = value
						return nil
					}),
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
					resource.TestCheckResourceAttrWith("alicloud_apig_policy.default", "id", func(value string) error {
						if policyId != "" && value != policyId {
							return fmt.Errorf("the in-place update replaced the policy: got %s, want %s", value, policyId)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith("alicloud_apig_policy_attachment.first", "id", func(value string) error {
						if firstAttachmentId != "" && value != firstAttachmentId {
							return fmt.Errorf("dropping the second attachment replaced the first one: got %s, want %s", value, firstAttachmentId)
						}
						return nil
					}),
				),
			},
			// An explicitly declared empty attach pair carries the standalone
			// meaning: the attachment fields are computed there, so the
			// backfilled values plan no change instead of a replacement.
			{
				Config: testAccApigStandalonePolicyEmptyPairConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy_update"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
					resource.TestCheckResourceAttrWith("alicloud_apig_policy.default", "id", func(value string) error {
						if policyId != "" && value != policyId {
							return fmt.Errorf("the explicitly empty attach pair replaced the policy: got %s, want %s", value, policyId)
						}
						return nil
					}),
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
			// Importing the policy backfills its attachment fields from the
			// mounts the attachment resources manage. The fields are computed,
			// so the backfilled state matches the standalone configuration
			// (which declares none of them) without a plan diff. The import is
			// persisted so the plan step below really runs against the imported
			// state: the policy entry has to leave the state first, because
			// terraform import refuses an address the state already manages.
			{
				ResourceName:      "alicloud_apig_policy.default",
				ImportState:       true,
				ImportStateVerify: true,
				// An import records "imported" ownership instead of the
				// standalone marker of the pre-import state.
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
				ImportStatePersist:      true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					resourceState, ok := state.RootModule().Resources["alicloud_apig_policy.default"]
					if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
						return "", fmt.Errorf("APIG Policy alicloud_apig_policy.default is missing from the pre-import state")
					}
					if err := testAccRemoveApigPolicyFromState(workingDir); err != nil {
						return "", err
					}
					return resourceState.Primary.ID, nil
				},
			},
			// The import must not turn the standalone policy into a planned
			// replacement: this plan runs on the persisted imported state and
			// must stay empty even though it records the attachment fields
			// (AC5 import regression guard).
			{
				Config:   testAccApigStandalonePolicyUpdateConfig(name),
				PlanOnly: true,
			},
			{
				ResourceName:      "alicloud_apig_policy_attachment.first",
				ImportState:       true,
				ImportStateVerify: true,
				// config mirrors the policy configuration read from
				// GetPolicyAttachment; the policy update above changes it and
				// the attachment resource does not manage it, so its recorded
				// value legitimately lags a fresh import. The attachment's own
				// identity attributes (id, gateway, environment, resource and
				// type) stay verified.
				ImportStateVerifyIgnore: []string{"config"},
			},
		},
	})
}

// A standalone configuration that declares gateway_id and environment_id
// without the attach pair must apply and refresh stably: the v2 CreatePolicy
// body carries only the policy itself and the reads keep the declared values
// instead of clearing them as an empty attachment set would. Removing the last
// mount the attachment resource manages must keep those declared values as
// well: clearing them would replace the policy whose last mount was removed.
func TestAccAliCloudApigPolicy_standaloneScopedFields(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigStandalonePolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigStandalonePolicyScopedAttachmentConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "gateway_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "environment_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
				),
			},
			// Dropping the only attachment leaves the policy without mounts:
			// the declared gateway_id and environment_id must survive the
			// empty-attachment convergence.
			{
				Config: testAccApigStandalonePolicyScopedConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "gateway_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "environment_id"),
				),
			},
			// A refresh after the mount is gone converges the backfilled
			// attachment fields to empty while the declared gateway_id and
			// environment_id survive.
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "attach_resource_type", ""),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "attach_resource_ids.#", "0"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "gateway_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "environment_id"),
				),
			},
			// Importing reads the policy without mounts; the declared scoped
			// fields are not part of the imported state, as the note on
			// standalone configurations documents.
			{
				ResourceName:            "alicloud_apig_policy.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"gateway_id", "environment_id", "attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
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

# Create the network fixtures instead of reading the shared
# "default-NODELETING" VPC, which is absent from some test accounts and
# broke the pre-apply plan.
resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = "${var.name}-vpc"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-b"
  cidr_block   = "192.168.15.0/24"
  vswitch_name = "${var.name}-vsw"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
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

// testAccApigStandalonePolicyEmptyPairConfig declares the attach pair with
// explicit empty values: the pair is treated like an omitted one, so the
// backfilled attachment fields of the standalone policy plan no change.
func testAccApigStandalonePolicyEmptyPairConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name          = "${var.name}policy_update"
  policy_class_name    = "RateLimit"
  policy_config        = "{\"unit\":\"Minute\",\"limit\":1000,\"responseStatusCode\":429}"
  attach_resource_type = ""
  attach_resource_ids  = []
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

// testAccApigStandalonePolicyScopedAttachmentConfig declares gateway_id and
// environment_id on a standalone policy without the attach pair and mounts it
// through one attachment resource, so removing that attachment exercises the
// empty-attachment convergence against the declared scoped fields.
func testAccApigStandalonePolicyScopedAttachmentConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
  gateway_id        = alicloud_apig_gateway.default.id
  environment_id    = alicloud_apig_gateway.default.environments.0.environment_id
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

// testAccApigStandalonePolicyScopedConfig declares gateway_id and
// environment_id on a standalone policy without the attach pair: the fields
// are not sent by the v2 CreatePolicy body and the reads keep the declared
// values instead of clearing them as an empty attachment set would.
func testAccApigStandalonePolicyScopedConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
  gateway_id        = alicloud_apig_gateway.default.id
  environment_id    = alicloud_apig_gateway.default.environments.0.environment_id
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

// testAccApigStandalonePolicyOneSidedAttachConfig declares only
// attach_resource_type without attach_resource_ids: the schema's RequiredWith
// must reject the pair at plan time.
func testAccApigStandalonePolicyOneSidedAttachConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name          = "${var.name}policy"
  policy_class_name    = "RateLimit"
  policy_config        = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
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

// IpAccessControl coverage: the four security policy classes require
// policy_name in the create-and-attach mode, the multi-field JSON config must
// not drift when the service returns a different key order, a real config
// change must still be planned and applied, and importing verifies the
// backfilled attach fields while recording its own ownership markers.
func TestAccAliCloudApigPolicyIpAccessControl(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigStandalonePolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccApigIpAccessControlNoNameConfig(),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`'policy_name' is required for policy_class_name "IpAccessControl" in the create-and-attach mode`),
			},
			{
				Config:      testAccApigIpAccessControlRouteRefNoNameConfig(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`'policy_name' is required for policy_class_name "IpAccessControl" in the create-and-attach mode`),
			},
			{
				Config: testAccApigIpAccessControlPolicyConfig(name, name+"policy", "White", "10.10.0.0/16,192.168.1.1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_class_name", "IpAccessControl"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "policy_class_id"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "attach_resource_type", "GatewayRoute"),
					testAccApigPolicyConfigHasAttributes(map[string]interface{}{
						"name":                        name + "policy",
						"ipAccessControlResourceName": name + "route",
						"ipAccessControlResourceType": "GatewayRoute",
						"ipAccessControlType":         "White",
						"ipAccessControlContent":      "10.10.0.0/16,192.168.1.1",
						"protocolLayer":               "L7",
						"enable":                      true,
					}),
				),
			},
			{
				ResourceName:            "alicloud_apig_policy.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
			{
				Config: testAccApigIpAccessControlPolicyConfig(name, name+"policy", "Black", "10.20.0.0/16"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					testAccApigPolicyConfigHasAttributes(map[string]interface{}{
						"ipAccessControlType":    "Black",
						"ipAccessControlContent": "10.20.0.0/16",
						"enable":                 true,
					}),
				),
			},
			{
				ResourceName:            "alicloud_apig_policy.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_managed", "attach_owned_resource_ids", "attach_owned_resource_type", "attach_owned_gateway_id", "attach_owned_environment_id", "attach_declared_resource_type", "attach_declared_gateway_id", "attach_declared_environment_id"},
			},
		},
	})
}

func testAccApigIpAccessControlChain(name string) string {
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

resource "alicloud_apig_service" "default" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.default.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "ip access control policy test http api"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "default" {
  route_name  = "${var.name}route"
  http_api_id = alicloud_apig_http_api.default.id
  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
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
      service_id = alicloud_apig_service.default.id
    }
  }
}
`, name)
}

// testAccApigIpAccessControlNoNameConfig declares an IpAccessControl policy in
// the create-and-attach mode without policy_name: the plan must reject it
// before any resource is created.
func testAccApigIpAccessControlNoNameConfig() string {
	return `
resource "alicloud_apig_policy" "default" {
  attach_resource_type = "GatewayRoute"
  attach_resource_ids  = ["route-placeholder"]
  gateway_id           = "gw-placeholder"
  environment_id       = "env-placeholder"
  policy_class_name    = "IpAccessControl"
  policy_config = jsonencode({
    name                        = "ip-access-control-placeholder"
    ipAccessControlResourceName = "route-placeholder"
    ipAccessControlResourceType = "GatewayRoute"
    ipAccessControlType         = "White"
    ipAccessControlContent      = "10.10.0.0/16"
    protocolLayer               = "L7"
    enable                      = true
  })
}
`
}

// testAccApigIpAccessControlRouteRefNoNameConfig declares an IpAccessControl
// policy without policy_name whose attach_resource_ids references a route the
// same plan creates, so the attach ids are unknown while the plan validates
// the name rule.
func testAccApigIpAccessControlRouteRefNoNameConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  attach_resource_type = "GatewayRoute"
  attach_resource_ids  = [alicloud_apig_route.default.route_id]
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  policy_class_name    = "IpAccessControl"
  policy_config = jsonencode({
    name                        = "%sroute"
    ipAccessControlResourceName = "%sroute"
    ipAccessControlResourceType = "GatewayRoute"
    ipAccessControlType         = "White"
    ipAccessControlContent      = "10.10.0.0/16"
    protocolLayer               = "L7"
    enable                      = true
  })
}
`, testAccApigIpAccessControlChain(name), name, name)
}

func testAccApigIpAccessControlPolicyConfig(name, policyName, contentType, content string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  attach_resource_type = "GatewayRoute"
  attach_resource_ids  = [alicloud_apig_route.default.route_id]
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  policy_class_name    = "IpAccessControl"
  policy_name          = "%s"
  policy_config = jsonencode({
    name                        = "%s"
    description                 = "ip access control policy for %s"
    ipAccessControlResourceName = "%sroute"
    ipAccessControlResourceType = "GatewayRoute"
    ipAccessControlType         = "%s"
    ipAccessControlContent      = "%s"
    protocolLayer               = "L7"
    enable                      = true
  })
}
`, testAccApigIpAccessControlChain(name), policyName, policyName, policyName, name, contentType, content)
}

// testAccApigPolicyConfigHasAttributes decodes the policy_config stored in
// state and compares the listed members, so the assertion stays independent of
// the key order the service returns.
func testAccApigPolicyConfigHasAttributes(expected map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_apig_policy.default"]
		if !ok {
			return fmt.Errorf("alicloud_apig_policy.default is missing from state")
		}
		rawConfig := resourceState.Primary.Attributes["policy_config"]
		var actual map[string]interface{}
		if err := json.Unmarshal([]byte(rawConfig), &actual); err != nil {
			return fmt.Errorf("decode alicloud_apig_policy.default policy_config: %w", err)
		}
		for key, want := range expected {
			got, ok := actual[key]
			if !ok {
				return fmt.Errorf("policy_config is missing %q: %s", key, rawConfig)
			}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				return fmt.Errorf("policy_config[%q] = %v, want %v", key, got, want)
			}
		}
		return nil
	}
}

// Test Apig Policy. <<< Resource test cases, automatically generated.
