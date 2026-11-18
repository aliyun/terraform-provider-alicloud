package sae_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sae"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	saeLoadBalancerNlbResourceId   = "alicloud_sae_load_balancer_nlb.default"
	saeLoadBalancerNlbDataSourceId = "data.alicloud_sae_load_balancer_nlb.default"
)

func TestAccAliCloudSAELoadBalancerNlb_complete(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	dependence := AlicloudSAELoadBalancerNlbBasicDependence0(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				// AC1: bind the NLB instance with a TCP:80 -> 8080 listener on two zones.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "app_id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "nlb_id"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.nlb_id", saeLoadBalancerNlbResourceId, "nlb_id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "80"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8080"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				// AC4: import by the application ID and compare the imported state.
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC2: add a UDP:90 -> 9090 listener; the existing TCP listener stays.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.protocol", "UDP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.port", "90"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC2b: change the target port of the TCP listener; the listener is unbound and
				// rebound with the new target port instead of being updated in place.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8081
        protocol    = "TCP"
        cert_ids    = ""
      },
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8081",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8081"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC3: remove TCP:80 and keep only UDP:90. UnbindNlb must be called for the removed listener.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "UDP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "90"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC5: remove the binding while the application and the NLB instance stay alive,
				// then check the listeners are unbound from the cloud. The data source is left out
				// on purpose: it would be read during the plan, before the binding is destroyed.
				Config: dependence + `
output "app_id" {
  value = alicloud_sae_application.default.id
}

output "nlb_id" {
  value = alicloud_nlb_load_balancer.default.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSaeLoadBalancerNlbListenersRemoved(),
				),
			},
		},
	})
}

// TestAccAliCloudSAELoadBalancerNlb_basic covers the minimal configuration: address_type and
// zone_mappings are omitted and must be derived from the NLB instance.
func TestAccAliCloudSAELoadBalancerNlb_basic(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	dependence := AlicloudSAELoadBalancerNlbBasicDependence0(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + `
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
  nlb_id = alicloud_nlb_load_balancer.default.id

  listeners = [
    {
      port        = 80
      target_port = 8080
      protocol    = "TCP"
      cert_ids    = ""
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "id"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func AlicloudSAELoadBalancerNlbBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_regions" "default" {
  current = true
}

data "alicloud_nlb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  count        = 2
  vswitch_name = "${var.name}-${count.index}"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, count.index)
  zone_id      = data.alicloud_nlb_zones.default.zones[count.index].id
}

resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  address_type       = "Intranet"
  vpc_id             = alicloud_vpc.default.id

  zone_mappings {
    vswitch_id = alicloud_vswitch.default.0.id
    zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.default.1.id
    zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  }
}

resource "alicloud_sae_namespace" "default" {
  namespace_id          = "${data.alicloud_regions.default.regions.0.id}:%s"
  namespace_name        = var.name
  namespace_description = var.name
}

resource "alicloud_sae_application" "default" {
  app_name        = var.name
  app_description = var.name
  namespace_id    = alicloud_sae_namespace.default.namespace_id
  image_url       = "registry-vpc.%s.aliyuncs.com/lxepoo/apache-php5"
  package_type    = "Image"
  jdk             = "Open JDK 8"
  vpc_id          = alicloud_vpc.default.id
  vswitch_id      = alicloud_vswitch.default.0.id
  timezone        = "Asia/Shanghai"
  replicas        = 1
  cpu             = 500
  memory          = 2048
}
`, name, name, acctest.DefaultRegionToTest)
}

func saeLoadBalancerNlbConfig(listeners string) string {
	return fmt.Sprintf(`
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id       = alicloud_sae_application.default.id
  nlb_id       = alicloud_nlb_load_balancer.default.id
  address_type = "Intranet"

  zone_mappings = [
    {
      vswitch_id = alicloud_vswitch.default.0.id
      zone_id    = data.alicloud_nlb_zones.default.zones.0.id
    },
    {
      vswitch_id = alicloud_vswitch.default.1.id
      zone_id    = data.alicloud_nlb_zones.default.zones.1.id
    },
  ]

  listeners = %s
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`, listeners)
}

func testAccCheckSaeLoadBalancerNlbDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sae_load_balancer_nlb" {
			continue
		}
		appId := rs.Primary.Attributes["app_id"]
		nlbId := rs.Primary.Attributes["nlb_id"]
		object, err := sae.NewService(client).DescribeApplicationNlbs(context.Background(), appId)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		instances, err := loadBalancerNlbInstancesForTest(object)
		if err != nil {
			return err
		}
		if _, ok := instances[nlbId]; ok {
			return fmt.Errorf("%s still reports NLB instance %s bound to application %s", saeLoadBalancerNlbResourceId, nlbId, appId)
		}
	}
	return nil
}

func testAccCheckSaeLoadBalancerNlbListenersRemoved() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		appId, nlbId, err := saeLoadBalancerNlbOutputs(s)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := sae.NewService(client).DescribeApplicationNlbs(context.Background(), appId)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return err
		}
		instances, err := loadBalancerNlbInstancesForTest(object)
		if err != nil {
			return err
		}
		rawInstance, ok := instances[nlbId]
		if !ok {
			return nil
		}
		instance, ok := rawInstance.(map[string]interface{})
		if !ok {
			return fmt.Errorf("the description of NLB instance %s has unexpected type %T", nlbId, rawInstance)
		}
		rawListeners, ok := instance["Listeners"]
		if !ok || rawListeners == nil {
			return nil
		}
		listeners, ok := rawListeners.(map[string]interface{})
		if !ok {
			return fmt.Errorf("the listeners of NLB instance %s have unexpected type %T", nlbId, rawListeners)
		}
		if len(listeners) > 0 {
			return fmt.Errorf("application %s still reports listeners %v for NLB instance %s", appId, listeners, nlbId)
		}
		return nil
	}
}

func saeLoadBalancerNlbOutputs(s *terraform.State) (string, string, error) {
	root := s.RootModule()
	appOutput, ok := root.Outputs["app_id"]
	if !ok {
		return "", "", fmt.Errorf("the app_id output is missing from the test state")
	}
	nlbOutput, ok := root.Outputs["nlb_id"]
	if !ok {
		return "", "", fmt.Errorf("the nlb_id output is missing from the test state")
	}
	return fmt.Sprintf("%v", appOutput.Value), fmt.Sprintf("%v", nlbOutput.Value), nil
}

func loadBalancerNlbInstancesForTest(object map[string]interface{}) (map[string]interface{}, error) {
	if object == nil {
		return map[string]interface{}{}, nil
	}
	raw, ok := object["Instances"]
	if !ok || raw == nil {
		return map[string]interface{}{}, nil
	}
	instances, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances has unexpected type %T", raw)
	}
	return instances, nil
}
