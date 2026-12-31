package apig_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Source. >>> Resource test cases, hand-written.
func TestAccAliCloudApigSource_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_source.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigSourceMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigSource")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigsource%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigSourceBasicDependence)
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
					"type":              "K8S",
					"gateway_id":        "${alicloud_apig_gateway.default.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"k8s_source_info": []map[string]interface{}{
						{
							"cluster_id": "${alicloud_cs_managed_kubernetes.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":              "K8S",
						"gateway_id":        acctest.CHECKSET,
						"resource_group_id": acctest.CHECKSET,
						"k8s_source_info.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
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

func TestAccAliCloudApigSource_authorizeSecurityGroupRules(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_source.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigSourceMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigSource")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigsource%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, sourceSecurityGroupRulesDependence)
	securityGroupRulesCheck := resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(resourceId, "k8s_source_info.0.authorize_security_group_rules.#", "2"),
		testCheckSourceSecurityGroupRule(resourceId, "alicloud_security_group.default", "Allow gateway access on ports 8080-8082 and 8443", "8080/8082", "8443/8443"),
		testCheckSourceSecurityGroupRule(resourceId, "alicloud_security_group.additional", "Allow gateway access on ports 9090-9092", "9090/9092"),
	)
	// GetSource omits these create-only rules, so this scenario has no import verification.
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
					"type":              "K8S",
					"gateway_id":        "${alicloud_apig_gateway.default.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"k8s_source_info": []map[string]interface{}{
						{
							"cluster_id": "${alicloud_cs_managed_kubernetes.default.id}",
							"authorize_security_group_rules": []map[string]interface{}{
								{
									"security_group_id": "${alicloud_security_group.default.id}",
									"port_ranges":       []string{"8080/8082", "8443/8443"},
									"description":       "Allow gateway access on ports 8080-8082 and 8443",
								},
								{
									"security_group_id": "${alicloud_security_group.additional.id}",
									"port_ranges":       []string{"9090/9092"},
									"description":       "Allow gateway access on ports 9090-9092",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":              "K8S",
						"gateway_id":        acctest.CHECKSET,
						"resource_group_id": acctest.CHECKSET,
						"k8s_source_info.#": "1",
					}),
					securityGroupRulesCheck,
				),
			},
			{
				PlanOnly: true,
				Config: testAccConfig(map[string]interface{}{
					"k8s_source_info": []map[string]interface{}{
						{
							"cluster_id":                     "${alicloud_cs_managed_kubernetes.default.id}",
							"authorize_security_group_rules": []map[string]interface{}{{}},
						},
					},
				}),
				ExpectError: regexp.MustCompile("k8s_source_info.authorize_security_group_rules must not contain an empty rule"),
			},
		},
	})
}

// waitApigSourceGatewayRunning waits for the gateway fixture to return to the
// Running state after the nacos source is removed. Deleting that source leaves
// the dependent gateway temporarily non-Running, and the following fixture
// teardown is rejected with Conflict.GatewayStatusInvalidForbidden when the
// gateway is deleted in that window.
func waitApigSourceGatewayRunning(gatewayResourceAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		gatewayResource, ok := s.RootModule().Resources[gatewayResourceAddress]
		if !ok || gatewayResource.Primary == nil {
			return fmt.Errorf("%s has no primary state", gatewayResourceAddress)
		}
		apigService := apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		deadline := time.Now().Add(10 * time.Minute)
		for {
			object, err := apigService.DescribeApigGateway(gatewayResource.Primary.ID)
			status := fmt.Sprint(object["status"])
			if err == nil && status == "Running" {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("gateway %s did not reach Running: status=%q err=%v", gatewayResource.Primary.ID, status, err)
			}
			time.Sleep(10 * time.Second)
		}
	}
}

func testAccCaptureApigSourceID(resourceAddress string, sourceID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		sourceResource, ok := s.RootModule().Resources[resourceAddress]
		if !ok || sourceResource.Primary == nil || sourceResource.Primary.ID == "" {
			return fmt.Errorf("%s has no primary id in state", resourceAddress)
		}
		*sourceID = sourceResource.Primary.ID
		return nil
	}
}

func testAccCheckApigSourceAbsent(sourceID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *sourceID == "" {
			return fmt.Errorf("the apig source id was not captured before removal")
		}
		apigService := apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		deadline := time.Now().Add(2 * time.Minute)
		for {
			_, err := apigService.DescribeApigSource(*sourceID)
			if errs.NotFoundError(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("describing source %s after removal failed: %v", *sourceID, err)
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("source %s still exists after removal", *sourceID)
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func testCheckSourceSecurityGroupRule(resourceAddress, securityGroupAddress, description string, expectedPortRanges ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		sourceResource, ok := s.RootModule().Resources[resourceAddress]
		if !ok || sourceResource.Primary == nil {
			return fmt.Errorf("%s has no primary state", resourceAddress)
		}
		securityGroupResource, ok := s.RootModule().Resources[securityGroupAddress]
		if !ok || securityGroupResource.Primary == nil {
			return fmt.Errorf("%s has no primary state", securityGroupAddress)
		}
		securityGroupId := securityGroupResource.Primary.Attributes["id"]
		attributes := sourceResource.Primary.Attributes
		rulesPrefix := "k8s_source_info.0.authorize_security_group_rules."
		for key, value := range attributes {
			if !strings.HasPrefix(key, rulesPrefix) || !strings.HasSuffix(key, ".security_group_id") || value != securityGroupId {
				continue
			}
			rulePrefix := strings.TrimSuffix(key, "security_group_id")
			if actualDescription := attributes[rulePrefix+"description"]; actualDescription != description {
				return fmt.Errorf("security group %s rule description is %q, expected %q", securityGroupId, actualDescription, description)
			}
			portPrefix := rulePrefix + "port_ranges."
			actualPortRanges := make(map[string]struct{})
			for attribute, portRange := range attributes {
				if strings.HasPrefix(attribute, portPrefix) && attribute != portPrefix+"#" {
					actualPortRanges[portRange] = struct{}{}
				}
			}
			if len(actualPortRanges) != len(expectedPortRanges) {
				return fmt.Errorf("security group %s rule has %d port ranges, expected %d", securityGroupId, len(actualPortRanges), len(expectedPortRanges))
			}
			for _, portRange := range expectedPortRanges {
				if _, ok := actualPortRanges[portRange]; !ok {
					return fmt.Errorf("security group %s rule does not contain port range %q", securityGroupId, portRange)
				}
			}
			return nil
		}
		return fmt.Errorf("no authorize_security_group_rules element belongs to security group %s", securityGroupId)
	}
}

var AlicloudApigSourceMap = map[string]string{
	"create_time": acctest.CHECKSET,
	"source_name": acctest.CHECKSET,
	"update_time": acctest.CHECKSET,
}

func AlicloudApigSourceBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "default" {
    vpc_name   = var.name
    cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
    vswitch_name = var.name
    vpc_id       = alicloud_vpc.default.id
    zone_id      = "cn-hangzhou-i"
    cidr_block   = "192.168.8.0/24"
}

resource "alicloud_cs_managed_kubernetes" "default" {
    name                 = var.name
    cluster_spec         = "ack.pro.small"
    worker_vswitch_ids   = [alicloud_vswitch.default.id]
    pod_cidr             = "10.95.0.0/16"
    service_cidr         = "172.23.0.0/16"
    slb_internet_enabled = true
    new_nat_gateway      = true
    deletion_protection  = false
}

resource "alicloud_apig_gateway" "default" {
    gateway_name    = var.name
    spec            = "apigw.small.x1"
    gateway_edition = "Professional"
    gateway_type    = "API"
    payment_type    = "PayAsYouGo"
    vpc {
        vpc_id = alicloud_vpc.default.id
    }
    vswitch {
        vswitch_id = alicloud_vswitch.default.id
    }
    network_access_config {
        type = "Internet"
    }
    zone_config {
        select_option = "Auto"
    }
    log_config {
        sls {
            enable = false
        }
    }
}

`, name)
}

func sourceSecurityGroupRulesDependence(name string) string {
	return AlicloudApigSourceBasicDependence(name) + `
resource "alicloud_security_group" "default" {
    security_group_name = var.name
    vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_security_group" "additional" {
    security_group_name = "${var.name}-additional"
    vpc_id              = alicloud_vpc.default.id
}
`
}

func TestAccAliCloudApigSource_nacos(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_source.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigSourceNacosMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigSource")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigsource%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigSourceNacosDependence)
	var sourceId string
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
					"type":              "MSE_NACOS",
					"gateway_id":        "${alicloud_apig_gateway.default.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"nacos_source_info": []map[string]interface{}{
						{
							"instance_id": "${alicloud_mse_cluster.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":                "MSE_NACOS",
						"gateway_id":          acctest.CHECKSET,
						"resource_group_id":   acctest.CHECKSET,
						"nacos_source_info.#": "1",
					}),
					testAccCaptureApigSourceID(resourceId, &sourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: AlicloudApigSourceNacosDependence(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigSourceAbsent(&sourceId),
					waitApigSourceGatewayRunning("alicloud_apig_gateway.default"),
				),
			},
		},
	})
}

var AlicloudApigSourceNacosMap = map[string]string{
	"create_time": acctest.CHECKSET,
	"source_name": acctest.CHECKSET,
	"update_time": acctest.CHECKSET,
}

func AlicloudApigSourceNacosDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "default" {
    vpc_name   = var.name
    cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
    vswitch_name = var.name
    vpc_id       = alicloud_vpc.default.id
    zone_id      = "cn-hangzhou-i"
    cidr_block   = "192.168.8.0/24"
}

resource "alicloud_mse_cluster" "default" {
    cluster_specification = "MSE_SC_1_2_60_c"
    cluster_type          = "Nacos-Ans"
    cluster_version       = "NACOS_2_0_0"
    instance_count        = 3
    net_type              = "privatenet"
    vswitch_id            = alicloud_vswitch.default.id
    connection_type       = "slb"
    pub_network_flow      = "1"
    mse_version           = "mse_pro"
    vpc_id                = alicloud_vpc.default.id
}

resource "alicloud_apig_gateway" "default" {
    gateway_name    = var.name
    spec            = "apigw.small.x1"
    gateway_edition = "Professional"
    gateway_type    = "API"
    payment_type    = "PayAsYouGo"
    vpc {
        vpc_id = alicloud_vpc.default.id
    }
    vswitch {
        vswitch_id = alicloud_vswitch.default.id
    }
    network_access_config {
        type = "Internet"
    }
    zone_config {
        select_option = "Auto"
    }
    log_config {
        sls {
            enable = false
        }
    }
}

`, name)
}

func apigSourceNotFoundError(id string) error {
	return errs.WrapErrorf(errs.NotFoundErr("Source", id), errs.NotFoundMsg, "NotFound.ServiceSourceNotFound")
}

// TestUnitAliCloudApigSourceUpdateRefreshNotFoundTerminatesWait guards F-02:
// when DescribeApigSource reports the source is gone during the
// resource_group_id update wait, the waiter must stop with a recognizable
// NotFound error instead of polling until TimeoutUpdate.
func TestUnitAliCloudApigSourceUpdateRefreshNotFoundTerminatesWait(t *testing.T) {
	attempts := 0
	refresh := apig.NewService(nil).ApigSourceStateRefreshFuncWithApi("src-unit", "resourceGroupId", nil, func(id string) (map[string]interface{}, error) {
		attempts++
		return nil, apigSourceNotFoundError(id)
	})
	stateConf := helper.BuildStateConf([]string{}, []string{"rg-target"}, 5*time.Second, 0, refresh)
	start := time.Now()
	_, err := stateConf.WaitForState()
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected a NotFound error instead of waiting until timeout")
	}
	if !errs.NotFoundError(err) {
		t.Fatalf("expected a recognizable NotFound error, got %v", err)
	}
	if attempts != 1 {
		t.Fatalf("expected the waiter to stop after 1 refresh, got %d", attempts)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("expected the waiter to fail fast, elapsed %s", elapsed)
	}
}

// TestUnitAliCloudApigSourceUpdateRefreshMissingAttributeTerminatesWait guards
// F-02: a GetSource response without resourceGroupId (missing key or null
// value) must not be treated as a waitable empty status until TimeoutUpdate.
func TestUnitAliCloudApigSourceUpdateRefreshMissingAttributeTerminatesWait(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
	}{
		{
			name:   "missing resourceGroupId key",
			object: map[string]interface{}{"gatewayId": "gw-unit"},
		},
		{
			name:   "null resourceGroupId value",
			object: map[string]interface{}{"gatewayId": "gw-unit", "resourceGroupId": nil},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			object := tc.object
			refresh := apig.NewService(nil).ApigSourceStateRefreshFuncWithApi("src-unit", "resourceGroupId", nil, func(id string) (map[string]interface{}, error) {
				attempts++
				return object, nil
			})
			stateConf := helper.BuildStateConf([]string{}, []string{"rg-target"}, 5*time.Second, 0, refresh)
			start := time.Now()
			_, err := stateConf.WaitForState()
			elapsed := time.Since(start)

			if err == nil {
				t.Fatal("expected a missing attribute error instead of waiting until timeout")
			}
			if !strings.Contains(err.Error(), "resourceGroupId") || !strings.Contains(err.Error(), "missing or null") {
				t.Fatalf("expected a readable missing attribute error, got %v", err)
			}
			if attempts != 1 {
				t.Fatalf("expected the waiter to stop after 1 refresh, got %d", attempts)
			}
			if elapsed > 2*time.Second {
				t.Fatalf("expected the waiter to fail fast, elapsed %s", elapsed)
			}
		})
	}
}

// TestUnitAliCloudApigSourceUpdateRefreshTargetReached keeps the normal
// resource_group_id update convergence behavior.
func TestUnitAliCloudApigSourceUpdateRefreshTargetReached(t *testing.T) {
	attempts := 0
	refresh := apig.NewService(nil).ApigSourceStateRefreshFuncWithApi("src-unit", "resourceGroupId", nil, func(id string) (map[string]interface{}, error) {
		attempts++
		return map[string]interface{}{"gatewayId": "gw-unit", "resourceGroupId": "rg-target"}, nil
	})
	stateConf := helper.BuildStateConf([]string{}, []string{"rg-target"}, 5*time.Second, 0, refresh)
	result, err := stateConf.WaitForState()

	if err != nil {
		t.Fatalf("expected the waiter to converge on rg-target, got %v", err)
	}
	if result == nil {
		t.Fatal("expected the matched source object, got nil")
	}
	if attempts != 1 {
		t.Fatalf("expected convergence after 1 refresh, got %d", attempts)
	}
}

// TestUnitAliCloudApigSourceUpdateRefreshPendingStatus verifies that a status
// which is neither the target nor an error is still reported as a pending
// state for the update wait, so propagation of the new resource group keeps
// polling instead of failing.
func TestUnitAliCloudApigSourceUpdateRefreshPendingStatus(t *testing.T) {
	statuses := []string{"rg-old", "rg-target"}
	attempts := 0
	refresh := apig.NewService(nil).ApigSourceStateRefreshFuncWithApi("src-unit", "resourceGroupId", nil, func(id string) (map[string]interface{}, error) {
		status := statuses[attempts]
		attempts++
		return map[string]interface{}{"gatewayId": "gw-unit", "resourceGroupId": status}, nil
	})

	_, status, err := refresh()
	if err != nil || status != "rg-old" {
		t.Fatalf("expected pending status rg-old, got status=%q err=%v", status, err)
	}
	_, status, err = refresh()
	if err != nil || status != "rg-target" {
		t.Fatalf("expected target status rg-target, got status=%q err=%v", status, err)
	}
}

// Test Apig Source. <<< Resource test cases, hand-written.
