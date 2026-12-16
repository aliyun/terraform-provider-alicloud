package cloudfirewall_test

import (
	"context"
	json "encoding/json"
	"fmt"
	http "net/http"
	httptest "net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	connectivity "github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass asset_region_resource_types -- pre-existing list unchanged by this PR

func TestAccAliCloudCloudFirewallAddressBook_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":   name,
					"group_type":   "ip",
					"description":  name,
					"address_list": []string{"10.21.0.0/16", "10.22.0.0/16", "10.168.0.0/16"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":     name,
						"group_type":     "ip",
						"description":    name,
						"address_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "en",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"10.21.0.0/16"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_list.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":   name,
					"group_type":   "ipv6",
					"description":  name,
					"address_list": []string{"::1/128", "::2/128", "::3/128"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":     name,
						"group_type":     "ipv6",
						"description":    name,
						"address_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "en",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"::1/128"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_list.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":   name,
					"group_type":   "domain",
					"description":  name,
					"address_list": []string{"alibaba.com", "aliyun.com", "alicloud.com"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":     name,
						"group_type":     "domain",
						"description":    name,
						"address_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "en",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"alibaba.com"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_list.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":   name,
					"group_type":   "port",
					"description":  name,
					"address_list": []string{"1", "1/1", "22/22", "88/88"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":     name,
						"group_type":     "port",
						"description":    name,
						"address_list.#": "3",
					}),
					resource.TestCheckResourceAttr(resourceId, "address_list.0", "1"),
					resource.TestCheckResourceAttr(resourceId, "address_list.1", "22/22"),
					resource.TestCheckResourceAttr(resourceId, "address_list.2", "88/88"),
					resource.TestCheckResourceAttr(resourceId, "address_list_count", "3"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "address_list"},
				ImportStateCheck:        testAccAddressBookImportNormalizedPorts,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"1/1", "1", "22/22", "88/88"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_list.#": "3",
					}),
					resource.TestCheckResourceAttr(resourceId, "address_list.0", "1"),
					resource.TestCheckResourceAttr(resourceId, "address_list.1", "22/22"),
					resource.TestCheckResourceAttr(resourceId, "address_list.2", "88/88"),
					resource.TestCheckResourceAttr(resourceId, "address_list_count", "3"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "address_list"},
				ImportStateCheck:        testAccAddressBookImportNormalizedPorts,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"1/1", "1", "22/22", "88/88"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "en",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"1/1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_list.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func testAccAddressBookImportNormalizedPorts(states []*terraform.InstanceState) error {
	if len(states) != 1 || states[0].Attributes["address_list.#"] != "3" {
		return fmt.Errorf("expected three normalized imported ports")
	}
	values := map[string]bool{
		states[0].Attributes["address_list.0"]: true,
		states[0].Attributes["address_list.1"]: true,
		states[0].Attributes["address_list.2"]: true,
	}
	if !values["1/1"] || !values["22/22"] || !values["88/88"] {
		return fmt.Errorf("imported ports do not match the deduplicated configuration")
	}
	return nil
}

func TestAccAliCloudCloudFirewallAddressBook_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":  name,
					"group_type":  "tag",
					"description": name,
					"ecs_tags": []map[string]interface{}{
						{
							"tag_key":   "created",
							"tag_value": "tfTestAcc0",
						},
						{
							"tag_key":   "for",
							"tag_value": "tfTestAcc1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":  name,
						"group_type":  "tag",
						"description": name,
						"ecs_tags.#":  "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_add_tag_ecs": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_add_tag_ecs": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_relation": "or",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_relation": "or",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "en",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ecs_tags": []map[string]interface{}{
						{
							"tag_key":   "created",
							"tag_value": "tfTestAcc0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ecs_tags.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic5(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":       name,
					"group_type":       "tag",
					"description":      name,
					"auto_add_tag_ecs": "1",
					"tag_relation":     "or",
					"lang":             "en",
					"ecs_tags": []map[string]interface{}{
						{
							"tag_key":   "created",
							"tag_value": "tfTestAcc0",
						},
						{
							"tag_key":   "for",
							"tag_value": "tfTestAcc1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":       name,
						"group_type":       "tag",
						"description":      name,
						"auto_add_tag_ecs": "1",
						"tag_relation":     "or",
						"lang":             "en",
						"ecs_tags.#":       "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_add_tag_ecs": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_add_tag_ecs": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_relation": "and",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_relation": "and",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "zh",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lang": "zh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ecs_tags": []map[string]interface{}{
						{
							"tag_key":   "created",
							"tag_value": "tfTestAcc0",
						},
						{
							"tag_key":   "for",
							"tag_value": "tfTestAcc1",
						},
						{
							"tag_key":   "by",
							"tag_value": "tfTestAcc2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ecs_tags.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic6(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":  name,
					"group_type":  "asset",
					"description": name,
					"asset_region_resource_types": []map[string]interface{}{
						{
							"asset_region_id": "all",
							"resource_type": []map[string]interface{}{
								{
									"ipv4": []map[string]interface{}{
										{
											"eip":                     "false",
											"ecs_eip":                 "false",
											"ecs_public_ip":           "false",
											"slb_eip":                 "false",
											"slb_public_ip":           "false",
											"nlb_eip":                 "false",
											"alb_eip":                 "false",
											"nat_eip":                 "false",
											"nat_public_ip":           "false",
											"eni_eip":                 "false",
											"ga_eip":                  "true",
											"api_gateway_eip":         "false",
											"ai_gateway_eip":          "false",
											"bastion_host_ip":         "true",
											"bastion_host_ingress_ip": "true",
											"bastion_host_egress_ip":  "true",
											"havip":                   "true",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":                    name,
						"group_type":                    "asset",
						"description":                   name,
						"asset_region_resource_types.#": "1",
						"asset_region_resource_types.0.asset_region_id":                        "all",
						"asset_region_resource_types.0.resource_type.#":                        "1",
						"asset_region_resource_types.0.resource_type.0.ipv4.#":                 "1",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.ga_eip":          "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.bastion_host_ip": "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.havip":           "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.eip":             "false",
						"address_list_count": acctest.CHECKSET,
						"reference_count":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name": name + "update",
					"asset_region_resource_types": []map[string]interface{}{
						{
							"asset_region_id": "all",
							"resource_type": []map[string]interface{}{
								{
									"ipv4": []map[string]interface{}{
										{
											"eip":                     "true",
											"ecs_eip":                 "true",
											"ecs_public_ip":           "true",
											"slb_eip":                 "true",
											"slb_public_ip":           "true",
											"nlb_eip":                 "true",
											"alb_eip":                 "true",
											"nat_eip":                 "true",
											"nat_public_ip":           "true",
											"eni_eip":                 "true",
											"ga_eip":                  "false",
											"api_gateway_eip":         "true",
											"ai_gateway_eip":          "true",
											"bastion_host_ip":         "false",
											"bastion_host_ingress_ip": "false",
											"bastion_host_egress_ip":  "false",
											"havip":                   "false",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name": name + "update",
						"asset_region_resource_types.0.asset_region_id":                        "all",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.eip":             "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.ecs_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.ecs_public_ip":   "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.slb_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.slb_public_ip":   "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.nlb_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.alb_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.nat_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.nat_public_ip":   "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.eni_eip":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.ga_eip":          "false",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.api_gateway_eip": "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.ai_gateway_eip":  "true",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.bastion_host_ip": "false",
						"asset_region_resource_types.0.resource_type.0.ipv4.0.havip":           "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"asset_member_uids": []string{"${data.alicloud_account.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"asset_member_uids.#": "1",
						"asset_member_uids.0": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "asset_region_resource_types.asset_region_id"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAddressBook_basic7(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewalladdressbook%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":  name,
					"group_type":  "assetIpv6",
					"description": name,
					"asset_region_resource_types": []map[string]interface{}{
						{
							"asset_region_id": "all",
							"resource_type": []map[string]interface{}{
								{
									"ipv6": []map[string]interface{}{
										{
											"ecs_ipv6":          "false",
											"slb_ipv6":          "false",
											"nlb_ipv6":          "false",
											"alb_ipv6":          "false",
											"eni_eipv6":         "false",
											"ga_eipv6":          "true",
											"api_gateway_eipv6": "false",
											"ai_gateway_eipv6":  "false",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":                    name,
						"group_type":                    "assetIpv6",
						"description":                   name,
						"asset_region_resource_types.#": "1",
						"asset_region_resource_types.0.asset_region_id":                 "all",
						"asset_region_resource_types.0.resource_type.#":                 "1",
						"asset_region_resource_types.0.resource_type.0.ipv6.#":          "1",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.ga_eipv6": "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.ecs_ipv6": "false",
						"address_list_count": acctest.CHECKSET,
						"reference_count":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"asset_region_resource_types": []map[string]interface{}{
						{
							"asset_region_id": "all",
							"resource_type": []map[string]interface{}{
								{
									"ipv6": []map[string]interface{}{
										{
											"ecs_ipv6":          "true",
											"slb_ipv6":          "true",
											"nlb_ipv6":          "true",
											"alb_ipv6":          "true",
											"eni_eipv6":         "true",
											"ga_eipv6":          "false",
											"api_gateway_eipv6": "true",
											"ai_gateway_eipv6":  "true",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"asset_region_resource_types.0.resource_type.0.ipv6.0.ecs_ipv6":          "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.slb_ipv6":          "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.nlb_ipv6":          "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.alb_ipv6":          "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.eni_eipv6":         "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.ga_eipv6":          "false",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.api_gateway_eipv6": "true",
						"asset_region_resource_types.0.resource_type.0.ipv6.0.ai_gateway_eipv6":  "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

var AliCloudCloudFirewallAddressBookMap0 = map[string]string{}

func AliCloudCloudFirewallAddressBookBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}
`, name)
}

// Exercise the real Read and SDK diff together: API response order must not
// create changes, while membership, multiplicity and complete values still do.
func TestUnitCloudFirewallAddressBookRefreshDiff(t *testing.T) {
	a, b, c := "192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"
	for _, tc := range []struct {
		name             string
		previous, remote []interface{}
		changed          bool
	}{
		{"same order", []interface{}{a, b, c}, []interface{}{a, b, c}, false},
		{"reverse", []interface{}{a, b, c}, []interface{}{c, b, a}, false},
		{"last to first", []interface{}{a, b, c}, []interface{}{c, a, b}, false},
		{"duplicate reorder", []interface{}{a, a, b}, []interface{}{b, a, a}, false},
		{"added", []interface{}{a, b}, []interface{}{c, b, a}, true},
		{"removed", []interface{}{a, b, c}, []interface{}{c, a}, true},
		{"replaced", []interface{}{a, b}, []interface{}{a, c}, true},
		{"duplicate count", []interface{}{a, a, b}, []interface{}{a, b, b}, true},
		{"description", []interface{}{a + " web", b}, []interface{}{b, a + " database"}, true},
		{"whitespace", []interface{}{a + " web", b}, []interface{}{b, a + "  web"}, true},
		{"case", []interface{}{"example.com Web", b}, []interface{}{b, "example.com web"}, true},
		{"empty member", []interface{}{a, ""}, []interface{}{a, b}, true},
		{"cleared", []interface{}{a, b}, []interface{}{}, true},
		{"empty", []interface{}{}, []interface{}{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			config := map[string]interface{}{"group_name": "test", "group_type": "ip", "description": "test", "address_list": tc.previous}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			d.SetId("address-book")
			client := cloudFirewallAddressBookTestClient(t, tc.remote)
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), d.State(), client)
			if diags.HasError() {
				t.Fatalf("%v", diags)
			}
			diff, err := r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			changed := diff != nil && !diff.Empty()
			if changed != tc.changed {
				t.Fatalf("changed=%v want=%v diff=%#v", changed, tc.changed, diff)
			}
		})
	}
}

func cloudFirewallAddressBookTestClient(t *testing.T, addresses []interface{}, inspect ...func(*http.Request)) *connectivity.AliyunClient {
	return addressBookTestClientForGroup(t, "ip", addresses, inspect...)
}

func addressBookTestClientForGroup(t *testing.T, groupType string, addresses []interface{}, inspect ...func(*http.Request)) *connectivity.AliyunClient {
	t.Helper()
	acl := map[string]interface{}{
		"GroupUuid": "address-book", "GroupName": "test", "GroupType": groupType, "Description": "test", "AddressList": addresses, "AddressListCount": len(addresses), "TagList": []interface{}{},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		for _, check := range inspect {
			check(req)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"Acls": []interface{}{acl}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &connectivity.Config{AccessKey: "test-key", SecretKey: "test-secret", Credential: credential, RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http", Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cloudfw", endpoint)
	return client
}

func TestUnitCloudFirewallAddressBookConfiguredDiff(t *testing.T) {
	a, b := "192.0.2.1/32", "198.51.100.1/32"
	for _, tc := range []struct {
		name        string
		addresses   interface{}
		omitted     bool
		description string
		changed     bool
	}{
		{"same", []interface{}{a, b}, false, "test", false},
		{"configured reorder", []interface{}{b, a}, false, "test", true},
		{"computed omitted", nil, true, "test", false},
		// The SDK plans an unknown count for an entirely unknown Optional+Computed list.
		{"whole list unknown", "74D93920-ED26-11E3-AC10-0800200C9A66", false, "test", true},
		{"unknown element", []interface{}{a, "74D93920-ED26-11E3-AC10-0800200C9A66"}, false, "test", true},
		{"other change", []interface{}{a, b}, false, "updated", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"group_name": "test", "group_type": "ip", "description": "test", "address_list": []interface{}{a, b}})
			d.SetId("address-book")
			config := map[string]interface{}{"group_name": "test", "group_type": "ip", "description": tc.description}
			if !tc.omitted {
				config["address_list"] = tc.addresses
			}
			diff, err := r.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed := diff != nil && !diff.Empty(); changed != tc.changed {
				t.Fatalf("changed=%v want=%v diff=%#v", changed, tc.changed, diff)
			}
			if tc.name == "whole list unknown" {
				count := diff.Attributes["address_list.#"]
				if count == nil || !count.NewComputed {
					t.Fatal("unknown list count must remain computed in the plan")
				}
				if len(diff.Attributes) != 1 {
					t.Fatalf("unknown list must not produce concrete element changes: %#v", diff.Attributes)
				}
				client := cloudFirewallAddressBookTestClient(t, []interface{}{a, b}, func(req *http.Request) {
					if err := req.ParseForm(); err != nil {
						t.Error(err)
					}
					if req.Form.Get("Action") == "ModifyAddressBook" && req.Form.Has("AddressList") {
						t.Errorf("unknown list must not be sent to the API: %q", req.Form.Get("AddressList"))
					}
				})
				applied, diags := r.Apply(context.Background(), d.State(), diff, client)
				if diags.HasError() {
					t.Fatalf("apply unknown list: %v", diags)
				}
				if applied.Attributes["address_list.#"] != "2" || applied.Attributes["address_list.0"] != a || applied.Attributes["address_list.1"] != b {
					t.Fatalf("apply must preserve remote addresses: %#v", applied.Attributes)
				}
			}
			if tc.name == "other change" && diff.Attributes["description"] == nil {
				t.Fatal("description diff lost")
			}
		})
	}
}

func TestUnitCloudFirewallAddressBookApplyOrder(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallAddressBook()
	a, b := "192.0.2.1/32", "198.51.100.1/32"
	config := map[string]interface{}{"group_name": "test", "group_type": "ip", "description": "test", "address_list": []interface{}{a, b}}
	d := schema.TestResourceDataRaw(t, r.Schema, config)
	d.SetId("address-book")
	client := cloudFirewallAddressBookTestClient(t, []interface{}{a, b})
	for _, addresses := range [][]interface{}{{b, a}, {a, b}} {
		config["address_list"] = addresses
		diff, err := r.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || diff.Empty() {
			t.Fatal("configured order change must have a plan")
		}
		applied, diags := r.Apply(context.Background(), d.State(), diff, client)
		if diags.HasError() {
			t.Fatalf("%v", diags)
		}
		refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), applied, client)
		if diags.HasError() {
			t.Fatalf("%v", diags)
		}
		diff, err = r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("order did not converge after apply and refresh: %#v", diff)
		}
		d = r.Data(refreshed)
	}
}

func TestAccAliCloudCloudFirewallAddressBook_addressListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	name := fmt.Sprintf("tf-testacc-address-order-%d", tfacctest.RandIntRange(10000, 99999))
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckWithRegions(t, true, connectivity.CloudFirewallSupportRegions) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{Config: testAccConfig(map[string]interface{}{"group_name": name, "group_type": "ip", "description": name, "address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"}})},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"203.0.113.1/32", "192.0.2.1/32", "198.51.100.1/32"}}), PlanOnly: true, ExpectNonEmptyPlan: true},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"203.0.113.1/32", "192.0.2.1/32", "198.51.100.1/32"}}), Check: resource.TestCheckResourceAttr(resourceId, "address_list.0", "203.0.113.1/32")},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"}}), PlanOnly: true, ExpectNonEmptyPlan: true},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"}}), Check: resource.TestCheckResourceAttr(resourceId, "address_list.0", "192.0.2.1/32")},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32", "192.0.2.2/32"}}), Check: resource.TestCheckResourceAttr(resourceId, "address_list.#", "4")},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"192.0.2.1/32", "198.51.100.1/32"}}), Check: resource.TestCheckResourceAttr(resourceId, "address_list.#", "2")},
			{Config: testAccConfig(map[string]interface{}{"address_list": []string{"192.0.2.1/32", "203.0.113.1/32"}}), Check: resource.TestCheckResourceAttr(resourceId, "address_list.1", "203.0.113.1/32")},
			// Imported lists have no prior configured order. Verify membership below;
			// and require the following configured apply to converge after refresh.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"address_list"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0].Attributes["address_list.#"] != "2" {
						return fmt.Errorf("expected two imported addresses")
					}
					values := map[string]bool{states[0].Attributes["address_list.0"]: true, states[0].Attributes["address_list.1"]: true}
					if !values["192.0.2.1/32"] || !values["203.0.113.1/32"] {
						return fmt.Errorf("imported addresses do not match configuration")
					}
					return nil
				}},
			{Config: testAccConfig(map[string]interface{}{})},
		},
	})
}

// Create an isolated member instead of depending on accounts already managed
// by the acceptance environment. Terraform destroys the address book, removes
// this member, then submits deletion of the newly created resource account.
func TestAccAliCloudCloudFirewallAddressBook_assetMemberUidsOrder(t *testing.T) {
	var v, member map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	memberResourceId := "alicloud_cloud_firewall_instance_member.order"
	name := fmt.Sprintf("tf-testacc-member-order-%d", tfacctest.RandIntRange(10000, 99999))
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	memberCheck := acctest.ResourceCheckInitWithDescribeMethod(memberResourceId, &member, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallInstanceMember")
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, cloudFirewallAddressBookMemberOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckWithRegions(t, true, connectivity.CloudFirewallSupportRegions) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             resource.ComposeTestCheckFunc(rac.CheckResourceDestroy(), memberCheck.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":                  name,
					"group_type":                  "asset",
					"description":                 name,
					"asset_member_uids":           []string{"${data.alicloud_account.default.id}", "${alicloud_cloud_firewall_instance_member.order.member_uid}"},
					"asset_region_resource_types": []map[string]interface{}{{"asset_region_id": "all", "resource_type": []map[string]interface{}{{"ipv4": []map[string]interface{}{{"eip": "true"}}}}}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(memberResourceId, "status", "normal"),
					resource.TestCheckResourceAttrPair(memberResourceId, "member_uid", "alicloud_resource_manager_account.order", "id"),
					resource.TestCheckResourceAttr(resourceId, "asset_member_uids.#", "2"),
					resource.TestCheckResourceAttrPair(resourceId, "asset_member_uids.0", "data.alicloud_account.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "asset_member_uids.1", memberResourceId, "member_uid"),
					func(s *terraform.State) error {
						attrs := s.RootModule().Resources[resourceId].Primary.Attributes
						if attrs["asset_member_uids.0"] == attrs["asset_member_uids.1"] {
							return fmt.Errorf("isolated member ordering test requires two distinct account IDs")
						}
						t.Log("isolated member fixture is normal and distinct from the current account")
						return nil
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"asset_member_uids": []string{"${alicloud_cloud_firewall_instance_member.order.member_uid}", "${data.alicloud_account.default.id}"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"asset_member_uids": []string{"${alicloud_cloud_firewall_instance_member.order.member_uid}", "${data.alicloud_account.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "asset_member_uids.#", "2"),
					resource.TestCheckResourceAttrPair(resourceId, "asset_member_uids.0", memberResourceId, "member_uid"),
					resource.TestCheckResourceAttrPair(resourceId, "asset_member_uids.1", "data.alicloud_account.default", "id"),
				),
			},
		},
	})
}

func cloudFirewallAddressBookMemberOrderDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "default" {}

resource "alicloud_resource_manager_account" "order" {
  display_name = var.name
}

resource "alicloud_cloud_firewall_instance_member" "order" {
  member_uid = alicloud_resource_manager_account.order.id
  member_desc = var.name
}
`, name)
}

func TestUnitCloudFirewallAddressBookImportOrder(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallAddressBook()
	client := cloudFirewallAddressBookTestClient(t, []interface{}{"198.51.100.1/32", "192.0.2.1/32", "192.0.2.1/32"})
	refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "address-book", Attributes: map[string]string{}}, client)
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	for key, want := range map[string]string{"address_list.#": "3", "address_list.0": "198.51.100.1/32", "address_list.1": "192.0.2.1/32", "address_list.2": "192.0.2.1/32"} {
		if got := refreshed.Attributes[key]; got != want {
			t.Fatalf("%s=%q want %q", key, got, want)
		}
	}
}

func TestUnitCloudFirewallAddressBookNewOccurrencesOrder(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallAddressBook()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"group_name": "test", "group_type": "ip", "description": "test", "address_list": []interface{}{"192.0.2.1/32"}})
	d.SetId("address-book")
	client := cloudFirewallAddressBookTestClient(t, []interface{}{"192.0.2.1/32", "198.51.100.1/32", "192.0.2.1/32"})
	refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), d.State(), client)
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	for key, want := range map[string]string{"address_list.#": "3", "address_list.0": "192.0.2.1/32", "address_list.1": "198.51.100.1/32", "address_list.2": "192.0.2.1/32"} {
		if got := refreshed.Attributes[key]; got != want {
			t.Fatalf("%s=%q want %q", key, got, want)
		}
	}
}

// A port address book may return a single port as the equivalent
// single-point range and in a different order. Refresh and plan must keep the
// configured representation and converge, while real port changes still plan.
func TestUnitAddressBookPortRefreshDiff(t *testing.T) {
	for _, tc := range []struct {
		name     string
		previous []interface{}
		remote   []interface{}
		changed  bool
		want     []interface{}
	}{
		{"single port normalized and reordered", []interface{}{"443", "8100/8110"}, []interface{}{"8100/8110", "443/443"}, false, nil},
		{"single port normalized same order", []interface{}{"443", "8100/8110"}, []interface{}{"443/443", "8100/8110"}, false, nil},
		{"configured range remote single", []interface{}{"443/443", "8100/8110"}, []interface{}{"8100/8110", "443"}, false, nil},
		{"configured range remote single only", []interface{}{"443/443"}, []interface{}{"443"}, false, nil},
		{"multiple single ports normalized", []interface{}{"80", "443"}, []interface{}{"443/443", "80/80"}, false, nil},
		{"equivalent configured duplicates", []interface{}{"443", "443/443"}, []interface{}{"443/443"}, false, []interface{}{"443"}},
		{"equivalent configured duplicates reversed", []interface{}{"443/443", "443"}, []interface{}{"443/443"}, false, []interface{}{"443/443"}},
		{"equivalent configured duplicates removed remotely", []interface{}{"443", "443/443"}, []interface{}{}, true, nil},
		{"added port", []interface{}{"443", "8100/8110"}, []interface{}{"8100/8110", "443/443", "80/80"}, true, nil},
		{"removed port", []interface{}{"443", "8100/8110"}, []interface{}{"8100/8110"}, true, nil},
		{"range endpoint changed", []interface{}{"443", "8100/8110"}, []interface{}{"8100/8111", "443/443"}, true, nil},
		{"single port changed", []interface{}{"443"}, []interface{}{"444/444"}, true, nil},
		{"multiplicity changed", []interface{}{"443"}, []interface{}{"443/443", "443/443"}, true, nil},
		{"multiplicity changed with equivalent config", []interface{}{"443", "443/443"}, []interface{}{"443/443", "443/443"}, true, nil},
		{"empty", []interface{}{}, []interface{}{}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			config := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": tc.previous}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			d.SetId("address-book")
			client := addressBookTestClientForGroup(t, "port", tc.remote)
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), d.State(), client)
			if diags.HasError() {
				t.Fatalf("%v", diags)
			}
			diff, err := r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed := diff != nil && !diff.Empty(); changed != tc.changed {
				t.Fatalf("changed=%v want=%v diff=%#v", changed, tc.changed, diff)
			}
			if got := refreshed.Attributes["address_list.#"]; got != fmt.Sprint(len(tc.remote)) {
				t.Fatalf("address_list.#=%q want remote count %d", got, len(tc.remote))
			}
			if got := refreshed.Attributes["address_list_count"]; got != fmt.Sprint(len(tc.remote)) {
				t.Fatalf("address_list_count=%q want remote count %d", got, len(tc.remote))
			}
			if !tc.changed {
				want := tc.want
				if want == nil {
					want = tc.previous
				}
				for i, want := range want {
					if got := refreshed.Attributes[fmt.Sprintf("address_list.%d", i)]; got != want.(string) {
						t.Fatalf("address_list.%d=%q want %q", i, got, want)
					}
				}
			}
		})
	}
}

func TestUnitAddressBookPortConfiguredDiff(t *testing.T) {
	single, portRange := "443", "8100/8110"
	for _, tc := range []struct {
		name       string
		previous   []interface{}
		remote     []interface{}
		configured []interface{}
		changed    bool
	}{
		{"unchanged equivalent order", []interface{}{single, portRange}, []interface{}{portRange, "443/443"}, []interface{}{single, portRange}, false},
		{"configured reorder", []interface{}{single, portRange}, []interface{}{portRange, "443/443"}, []interface{}{portRange, single}, false},
		{"configured single to range", []interface{}{single, portRange}, []interface{}{portRange, "443/443"}, []interface{}{"443/443", portRange}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			stateConfig := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": tc.previous}
			d := schema.TestResourceDataRaw(t, r.Schema, stateConfig)
			d.SetId("address-book")
			client := addressBookTestClientForGroup(t, "port", tc.remote)
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), d.State(), client)
			if diags.HasError() {
				t.Fatalf("%v", diags)
			}
			config := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": tc.configured}
			diff, err := r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed := diff != nil && !diff.Empty(); changed != tc.changed {
				t.Fatalf("changed=%v want=%v diff=%#v", changed, tc.changed, diff)
			}
		})
	}
}

func TestUnitAddressBookPortRepeatedPlan(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured []interface{}
		remote     []interface{}
		want       []string
		wantDiff   bool
	}{
		{"normalized and reordered", []interface{}{"443", "8100/8110"}, []interface{}{"8100/8110", "443/443"}, []string{"443", "8100/8110"}, false},
		{"equivalent configured duplicates", []interface{}{"443", "443/443"}, []interface{}{"443/443"}, []string{"443"}, false},
		{"equivalent configured duplicates reversed", []interface{}{"443/443", "443"}, []interface{}{"443/443"}, []string{"443/443"}, false},
		{"remote extra equivalent occurrence", []interface{}{"443", "443/443"}, []interface{}{"443/443", "443/443"}, []string{"443/443", "443/443"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			config := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": tc.configured}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			d.SetId("address-book")
			client := addressBookTestClientForGroup(t, "port", tc.remote)
			state := d.State()
			for i := 0; i < 3; i++ {
				refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), state, client)
				if diags.HasError() {
					t.Fatalf("refresh %d: %v", i, diags)
				}
				diff, err := r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatal(err)
				}
				if changed := diff != nil && !diff.Empty(); changed != tc.wantDiff {
					t.Fatalf("plan %d changed=%v want=%v diff=%#v", i, changed, tc.wantDiff, diff)
				}
				if got := refreshed.Attributes["address_list.#"]; got != fmt.Sprint(len(tc.want)) {
					t.Fatalf("plan %d address_list.#=%q want %d", i, got, len(tc.want))
				}
				if got := refreshed.Attributes["address_list_count"]; got != fmt.Sprint(len(tc.want)) {
					t.Fatalf("plan %d address_list_count=%q want %d", i, got, len(tc.want))
				}
				for idx, want := range tc.want {
					if got := refreshed.Attributes[fmt.Sprintf("address_list.%d", idx)]; got != want {
						t.Fatalf("plan %d address_list.%d=%q want %q", i, idx, got, want)
					}
				}
				state = refreshed
			}
		})
	}
}

func TestUnitAddressBookPortApplyConvergence(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallAddressBook()
	oldConfig := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": []interface{}{"443", "8100/8110"}}
	newConfig := map[string]interface{}{"group_name": "test", "group_type": "port", "description": "test", "address_list": []interface{}{"443", "8100/8111", "80"}}
	d := schema.TestResourceDataRaw(t, r.Schema, oldConfig)
	d.SetId("address-book")
	client := addressBookTestClientForGroup(t, "port", []interface{}{"80/80", "8100/8111", "443/443"})
	diff, err := r.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("real port change must have a plan")
	}
	applied, diags := r.Apply(context.Background(), d.State(), diff, client)
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	if applied.Attributes["address_list.#"] != "3" ||
		applied.Attributes["address_list.0"] != "443" ||
		applied.Attributes["address_list.1"] != "8100/8111" ||
		applied.Attributes["address_list.2"] != "80" {
		t.Fatalf("applied state must keep configured ports: %#v", applied.Attributes)
	}
	refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), applied, client)
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	diff, err = r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("plan did not converge after apply: %#v", diff)
	}
}

func TestUnitAddressBookPortEquivalenceNotAppliedToOtherGroups(t *testing.T) {
	for _, groupType := range []string{"ip", "ipv6", "domain"} {
		t.Run(groupType, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallAddressBook()
			config := map[string]interface{}{"group_name": "test", "group_type": groupType, "description": "test", "address_list": []interface{}{"443"}}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			d.SetId("address-book")
			client := addressBookTestClientForGroup(t, groupType, []interface{}{"443/443"})
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), d.State(), client)
			if diags.HasError() {
				t.Fatalf("%v", diags)
			}
			diff, err := r.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.Empty() {
				t.Fatalf("group_type %q must keep literal address comparison: %#v", groupType, diff)
			}
		})
	}
}

// Observe the service response directly, then keep configuration unchanged while
// Terraform refreshes and plans. Two fixed orders cover services that preserve
// submitted order as well as services that always normalize to one order.
func TestAccAliCloudCloudFirewallAddressBook_addressListRemoteOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_address_book.default"
	name := fmt.Sprintf("tf-testacc-remote-order-%d", tfacctest.RandIntRange(10000, 99999))
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallAddressBookMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCloudFirewallAddressBook")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudFirewallAddressBookBasicDependence0)
	observedDifferentOrder := false
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckWithRegions(t, true, connectivity.CloudFirewallSupportRegions) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":   name,
					"group_type":   "ip",
					"description":  name,
					"address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"},
				}),
				Check: testAccCloudFirewallAddressBookObserveRemoteOrder(t, resourceId,
					[]string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"}, &observedDifferentOrder),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"192.0.2.1/32", "198.51.100.1/32", "203.0.113.1/32"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				PreConfig: func() { t.Log("unchanged configuration A empty-plan step completed") },
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"203.0.113.1/32", "198.51.100.1/32", "192.0.2.1/32"},
				}),
				Check: testAccCloudFirewallAddressBookObserveRemoteOrder(t, resourceId,
					[]string{"203.0.113.1/32", "198.51.100.1/32", "192.0.2.1/32"}, &observedDifferentOrder),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_list": []string{"203.0.113.1/32", "198.51.100.1/32", "192.0.2.1/32"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: func(s *terraform.State) error {
					t.Log("unchanged configuration B empty-plan step completed")
					if !observedDifferentOrder {
						return fmt.Errorf("test did not observe remote address order differing from unchanged configuration")
					}
					t.Log("verified remote address order differs while unchanged configuration plans remain empty")
					return nil
				},
			},
		},
	})
}

func testAccCloudFirewallAddressBookObserveRemoteOrder(t *testing.T, resourceId string, configured []string, observed *bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		t.Helper()
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("test address book is missing from state")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		service := cloudfirewall.NewService(client)
		readDifferentOrder := func() (bool, error) {
			object, err := service.DescribeCloudFirewallAddressBook(rs.Primary.ID)
			if err != nil {
				return false, err
			}
			addresses, ok := object["AddressList"].([]interface{})
			if !ok || len(addresses) != len(configured) {
				return false, fmt.Errorf("remote address membership changed during ordering test")
			}
			remaining := make(map[string]int, len(configured))
			for _, address := range configured {
				remaining[address]++
			}
			differs := false
			for i, raw := range addresses {
				address, ok := raw.(string)
				if !ok || remaining[address] == 0 {
					return false, fmt.Errorf("remote address membership changed during ordering test")
				}
				remaining[address]--
				differs = differs || address != configured[i]
			}
			return differs, nil
		}
		differs, err := readDifferentOrder()
		if err != nil {
			return err
		}
		if !differs {
			reversed := make([]string, len(configured))
			for i, address := range configured {
				reversed[len(configured)-1-i] = address
			}
			request := map[string]interface{}{
				"GroupUuid":   rs.Primary.ID,
				"GroupName":   rs.Primary.Attributes["group_name"],
				"Description": rs.Primary.Attributes["description"],
				"AddressList": strings.Join(reversed, ","),
			}
			endpoint := ""
			err = resource.Retry(time.Minute, func() *resource.RetryError {
				_, err := client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", "ModifyAddressBook", nil, request, false, endpoint)
				if err == nil {
					return nil
				}
				if errs.IsExpectedErrors(err, []string{"not buy user"}) {
					endpoint = connectivity.CloudFirewallOpenAPIEndpointControlPolicy
					return resource.RetryableError(err)
				}
				if helper.NeedRetry(err) {
					return resource.RetryableError(err)
				}
				return resource.NonRetryableError(err)
			})
			if err != nil {
				return err
			}
			differs, err = readDifferentOrder()
			if err != nil {
				return err
			}
		}
		t.Logf("remote address order differs from unchanged configuration: %t", differs)
		*observed = *observed || differs
		return nil
	}
}
