package privatelink_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	privatelink "github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatelink"
	teststepconfig "github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudPrivatelinkVpcEndpointServiceUser_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_privatelink_vpc_endpoint_service_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPrivatelinkVpcEndpointServiceUserMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return privatelink.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePrivatelinkVpcEndpointServiceUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccVpcEndpointServiceUserTest%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPrivatelinkVpcEndpointServiceUserBasicDependence)
	var accountId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.PrivateLinkRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"user_id":    "${alicloud_ram_user.user.id}",
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_id": acctest.CHECKSET,
						"user_arn":   "",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "user_id", "alicloud_ram_user.user", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				// The config helper merges attributes across steps, so a
				// user_id from an earlier step must be removed explicitly:
				// these steps switch the entry to a user_arn-only form.
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "acs:ram:*:${data.alicloud_account.current.id}:*",
					"user_id":    acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccPrivateLinkAccountIdCapture(&accountId),
					testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "${data.alicloud_account.current.id}",
				}),
				Check: testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_id":    "${data.alicloud_account.current.id}",
					"user_arn":   "acs:ram:*:1234567890123456:*",
				}),
				ExpectError: regexp.MustCompile("Mismatch.UserIdAndUserArn"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "acs:ram:*:${data.alicloud_account.current.id}:*",
				}),
				Check: testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
			},
		},
	})
}

var AlicloudPrivatelinkVpcEndpointServiceUserMap = map[string]string{}

func AlicloudPrivatelinkVpcEndpointServiceUserBasicDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}
resource "alicloud_ram_user" "user" {
  name         = "%[1]s"
  display_name = "user_display_name"
  mobile       = "86-18688888888"
  email        = "hello.uuu@aaa.com"
  comments     = "yoyoyo"
}
resource "alicloud_privatelink_vpc_endpoint_service" "default" {
  service_description    = "%[1]s"
  connect_bandwidth      = 103
  auto_accept_connection = false
}
`, name)
}

func TestAccAliCloudPrivateLinkVpcEndpointServiceUser_basicArn(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_privatelink_vpc_endpoint_service_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPrivatelinkVpcEndpointServiceUserMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return privatelink.NewPrivateLinkServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePrivateLinkVpcEndpointServiceUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sprivatelinkvpcendpointserviceuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPrivateLinkVpcEndpointServiceUserBasicDependenceArn)
	var accountId string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "*",
				}),
				Check: testAccCheck(map[string]string{
					"service_id": acctest.CHECKSET,
					"user_arn":   "*",
					"user_id":    "",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				// The config helper merges attributes across steps, so a
				// user_id from an earlier step must be removed explicitly:
				// these steps switch the entry to a user_arn-only form.
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "acs:ram:*:${data.alicloud_account.current.id}:*",
					"user_id":    acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccPrivateLinkAccountIdCapture(&accountId),
					testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.default.id}",
					"user_arn":   "*",
				}),
				Check: testAccCheck(map[string]string{
					"service_id": acctest.CHECKSET,
					"user_arn":   "*",
					"user_id":    "",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func AlicloudPrivateLinkVpcEndpointServiceUserBasicDependenceArn(name string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}
resource "alicloud_privatelink_vpc_endpoint_service" "default" {
  service_description    = "%[1]s"
  connect_bandwidth      = 103
  auto_accept_connection = false
}
`, name)
}

func TestAccAliCloudPrivateLinkVpcEndpointServiceUser_basic4876(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_privatelink_vpc_endpoint_service_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPrivateLinkVpcEndpointServiceUserMap4876)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return privatelink.NewPrivateLinkServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePrivateLinkVpcEndpointServiceUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sprivatelinkvpcendpointserviceuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPrivateLinkVpcEndpointServiceUserBasicDependence4876)
	var accountId string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.defaultSaMoag.id}",
					"user_id":    "${data.alicloud_account.current.id}",
					"user_arn":   "acs:ram:*:${data.alicloud_account.current.id}:*",
					"dry_run":    "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccPrivateLinkAccountIdCapture(&accountId),
					testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
					testAccCheck(map[string]string{"dry_run": "false"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.defaultSaMoag.id}",
					"user_arn":   "${data.alicloud_account.current.id}",
				}),
				Check: testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.defaultSaMoag.id}",
					"user_id":    "${data.alicloud_account.current.id}",
					"user_arn":   "*",
				}),
				ExpectError: regexp.MustCompile("Mismatch.UserIdAndUserArn"),
			},
			{
				// Remove user_id carried over from step 1: the config helper
				// merges attributes across steps, and this step switches the
				// entry to the wildcard user_arn-only form.
				Config: testAccConfig(map[string]interface{}{
					"service_id": "${alicloud_privatelink_vpc_endpoint_service.defaultSaMoag.id}",
					"user_arn":   "*",
					"user_id":    acctest.REMOVEKEY,
				}),
				Check: testAccCheck(map[string]string{
					"user_arn": "*",
					"user_id":  "",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AlicloudPrivateLinkVpcEndpointServiceUserMap4876 = map[string]string{}

func TestAccAliCloudPrivateLinkVpcEndpointServiceUser_legacyState(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_privatelink_vpc_endpoint_service_user.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return privatelink.NewPrivateLinkServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePrivateLinkVpcEndpointServiceUser")
	rac := acctest.ResourceAttrCheckInit(rc, acctest.ResourceAttrInit(resourceId, map[string]string{}))
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-privatelink-legacy-%d", rand)
	legacyConfig := testAccPrivateLinkVpcEndpointServiceUserLegacyStateConfig(name)
	currentConfig := `terraform {
  required_providers {
    alicloud = {
      source  = "aliyun/alicloud"
      version = "=1.295.0"
    }
  }
}
` + legacyConfig
	var accountId, serviceId string
	legacyStateCheck := resource.ComposeTestCheckFunc(
		testAccPrivateLinkAccountIdCapture(&accountId),
		resource.TestCheckResourceAttrWith("alicloud_privatelink_vpc_endpoint_service.default", "id", func(v string) error {
			serviceId = v
			return nil
		}),
		testAccPrivateLinkCanonicalArnCheck(resourceId, &accountId),
		resource.TestCheckResourceAttrWith(resourceId, "id", func(v string) error {
			if accountId == "" || serviceId == "" {
				return fmt.Errorf("legacy state identity inputs are not initialized")
			}
			want := serviceId + ":" + accountId
			if v != want {
				return fmt.Errorf("expected unchanged two-segment legacy id %q, got %q", want, v)
			}
			return nil
		}),
	)
	currentConfigFile := filepath.Join(t.TempDir(), "main.tf")
	if err := os.WriteFile(currentConfigFile, []byte(currentConfig), 0600); err != nil {
		t.Fatalf("failed to write the pinned current-provider configuration: %s", err)
	}
	currentConfigFileFunc := func(_ teststepconfig.TestStepConfigRequest) string { return currentConfigFile }
	// The current factory must use the same address as the released provider that created the legacy state.
	t.Setenv("TF_ACC_PROVIDER_HOST", "registry.terraform.io")
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "aliyun")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.PrivateLinkRegions)
		},
		CheckDestroy: func(state *terraform.State) error {
			if acctest.Provider == nil || acctest.Provider.Meta() == nil {
				return fmt.Errorf("current provider is not initialized for legacy-state cleanup verification")
			}
			return rac.CheckResourceDestroy()(state)
		},
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"alicloud": {
						Source:            "aliyun/alicloud",
						VersionConstraint: "1.295.0",
					},
				},
				Config: legacyConfig,
				Check:  legacyStateCheck,
			},
			{
				ProviderFactories:  acctest.SDKProviderFactories,
				ConfigFile:         currentConfigFileFunc,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ProviderFactories: acctest.SDKProviderFactories,
				ConfigFile:        currentConfigFileFunc,
				Check:             legacyStateCheck,
			},
			{
				ProviderFactories:  acctest.SDKProviderFactories,
				ConfigFile:         currentConfigFileFunc,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ProviderFactories: acctest.SDKProviderFactories,
				ConfigFile:        currentConfigFileFunc,
				Check:             legacyStateCheck,
			},
			{
				ProviderFactories: acctest.SDKProviderFactories,
				ConfigFile:        currentConfigFileFunc,
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					if serviceId == "" || accountId == "" {
						return "", fmt.Errorf("legacy state identity inputs are not initialized")
					}
					return fmt.Sprintf("%s:%s:acs:ram:*:%s:*", serviceId, accountId, accountId), nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil {
						return fmt.Errorf("expected one imported legacy whitelist state, got %d", len(states))
					}
					wantId := fmt.Sprintf("%s:%s:acs:ram:*:%s:*", serviceId, accountId, accountId)
					if states[0].ID != wantId {
						return fmt.Errorf("expected imported id %q, got %q", wantId, states[0].ID)
					}
					wantAttributes := map[string]string{
						"service_id": serviceId,
						"user_id":    accountId,
						"user_arn":   fmt.Sprintf("acs:ram:*:%s:*", accountId),
					}
					for key, want := range wantAttributes {
						if got := states[0].Attributes[key]; got != want {
							return fmt.Errorf("expected imported %s %q, got %q", key, want, got)
						}
					}
					return nil
				},
			},
		},
	})
}

func testAccPrivateLinkVpcEndpointServiceUserLegacyStateConfig(name string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}

resource "alicloud_privatelink_vpc_endpoint_service" "default" {
  service_description    = "%[1]s"
  connect_bandwidth      = 103
  auto_accept_connection = false
}

resource "alicloud_privatelink_vpc_endpoint_service_user" "default" {
  service_id = alicloud_privatelink_vpc_endpoint_service.default.id
  user_id    = data.alicloud_account.current.id
  user_arn   = "acs:ram:*:${data.alicloud_account.current.id}:*"
}
`, name)
}

func testAccPrivateLinkAccountIdCapture(store *string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith("data.alicloud_account.current", "id", func(v string) error {
		if v == "" {
			return fmt.Errorf("data.alicloud_account.current.id is empty")
		}
		*store = v
		return nil
	})
}

func testAccPrivateLinkCanonicalArnCheck(resourceId string, accountId *string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrWith(resourceId, "user_arn", func(v string) error {
			want := fmt.Sprintf("acs:ram:*:%s:*", *accountId)
			if v != want {
				return fmt.Errorf("expected canonical ARN %q, got %q", want, v)
			}
			return nil
		}),
		resource.TestCheckResourceAttrWith(resourceId, "user_id", func(v string) error {
			if v != *accountId {
				return fmt.Errorf("expected user_id %q, got %q", *accountId, v)
			}
			return nil
		}),
	)
}

func AlicloudPrivateLinkVpcEndpointServiceUserBasicDependence4876(name string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}
resource "alicloud_privatelink_vpc_endpoint_service" "defaultSaMoag" {
  service_description    = "%[1]s"
  connect_bandwidth      = 103
  auto_accept_connection = false
}
`, name)
}
