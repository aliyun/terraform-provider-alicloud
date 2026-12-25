package cen_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudCenTransitRouter_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentransitrouter%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.CenTRSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_id": "${alicloud_cen_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttr("data.alicloud_cen_transit_router_route_tables.default", "tables.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "default_route_table_id", "data.alicloud_cen_transit_router_route_tables.default", "tables.0.transit_router_route_table_id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_description": name,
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
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func TestAccAliCloudCenTransitRouter_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentransitrouter%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.CenTRSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_id":                     "${alicloud_cen_instance.default.id}",
					"support_multicast":          "true",
					"transit_router_name":        name,
					"transit_router_description": name,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"dry_run": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id":                     acctest.CHECKSET,
						"support_multicast":          "true",
						"transit_router_name":        name,
						"transit_router_description": name,
						"tags.%":                     "2",
						"tags.Created":               "TF",
						"tags.For":                   "Test",
					}),
					resource.TestCheckResourceAttr("data.alicloud_cen_transit_router_route_tables.default", "tables.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "default_route_table_id", "data.alicloud_cen_transit_router_route_tables.default", "tables.0.transit_router_route_table_id"),
				),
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

var AliCloudCenTransitRouterMap0 = map[string]string{
	"create_time":            acctest.CHECKSET,
	"default_route_table_id": acctest.CHECKSET,
	"region_id":              acctest.CHECKSET,
	"status":                 acctest.CHECKSET,
	"transit_router_id":      acctest.CHECKSET,
	"type":                   acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	resource "alicloud_cen_instance" "default" {
		cen_instance_name = var.name
	}

	data "alicloud_cen_transit_router_route_tables" "default" {
		transit_router_id               = alicloud_cen_transit_router.default.transit_router_id
		transit_router_route_table_type = "System"
	}
	`, name)
}

func TestUnitAliCloudCenTransitRouter(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"cen_id":                     "cen_id",
		"transit_router_name":        "transit_router_name",
		"transit_router_description": "transit_router_description",
		"dry_run":                    false,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"TransitRouters": []interface{}{
			map[string]interface{}{
				"Status":                   "Active",
				"TransitRouterDescription": "transit_router_description",
				"TransitRouterName":        "transit_router_name",
				"Type":                     "type",
				"TransitRouterId":          "MockTransitRouterId",
				"CenId":                    "MockCenId",
			},
		},
		"TransitRouterRouteTables": []interface{}{
			map[string]interface{}{
				"TransitRouterRouteTableId":   "MockTransitRouterRouteTableId",
				"TransitRouterRouteTableType": "System",
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cen_transit_router", "MockCenId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["TransitRouterId"] = "MockTransitRouterId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := cen.ResourceAliCloudCenTransitRouterCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterId"))
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := cen.ResourceAliCloudCenTransitRouterUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTransitRouterAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"transit_router_description", "transit_router_name", "dry_run"} {
			switch p["alicloud_cen_transit_router"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTransitRouterNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"transit_router_description", "transit_router_name", "dry_run"} {
			switch p["alicloud_cen_transit_router"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := cen.ResourceAliCloudCenTransitRouterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})

		err := cen.ResourceAliCloudCenTransitRouterDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockParseResourceId", func(t *testing.T) {
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, nil)
		resourceData1.SetId("MockId")
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("RetryError")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterDelete(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeCenTransitRouterNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeCenTransitRouterNormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})
}

// Test Cen TransitRouter. >>> Resource test cases, automatically generated.
// Case TransitRouter_20241108_线上 8808
func TestAccAliCloudCenTransitRouter_basic8808(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap8808)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence8808)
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
					"support_multicast":          "false",
					"cen_id":                     "${alicloud_cen_instance.defaultJ5klsx.id}",
					"transit_router_name":        name,
					"transit_router_description": "rdktest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast":          "false",
						"cen_id":                     acctest.CHECKSET,
						"transit_router_name":        name,
						"transit_router_description": "rdktest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name":        name + "_update",
					"transit_router_description": "rdktestupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name":        name + "_update",
						"transit_router_description": "rdktestupdate",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap8808 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence8808(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultJ5klsx" {
  cen_instance_name = "rdktestname"
}


`, name)
}

// Case 全生命周期v2_副本_副本1723446157834 7503
func TestAccAliCloudCenTransitRouter_basic7503(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap7503)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence7503)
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
					"support_multicast":          "false",
					"cen_id":                     "${alicloud_cen_instance.defaultJ5klsx.id}",
					"transit_router_name":        name,
					"transit_router_description": "rdktest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast":          "false",
						"cen_id":                     acctest.CHECKSET,
						"transit_router_name":        name,
						"transit_router_description": "rdktest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name":        name + "_update",
					"transit_router_description": "rdktestupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name":        name + "_update",
						"transit_router_description": "rdktestupdate",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap7503 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence7503(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultJ5klsx" {
  cen_instance_name = "rdktestname"
}


`, name)
}

// Case 全生命周期v2_副本 7166
func TestAccAliCloudCenTransitRouter_basic7166(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap7166)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence7166)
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
					"support_multicast":          "false",
					"cen_id":                     "${alicloud_cen_instance.defaultJ5klsx.id}",
					"transit_router_name":        name,
					"transit_router_description": "rdktest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast":          "false",
						"cen_id":                     acctest.CHECKSET,
						"transit_router_name":        name,
						"transit_router_description": "rdktest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name":        name + "_update",
					"transit_router_description": "rdktestupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name":        name + "_update",
						"transit_router_description": "rdktestupdate",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap7166 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence7166(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultJ5klsx" {
  cen_instance_name = "rdktestname"
}


`, name)
}

// Case 全生命周期v2 4512
func TestAccAliCloudCenTransitRouter_basic4512(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap4512)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence4512)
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
					"support_multicast":          "false",
					"cen_id":                     "${alicloud_cen_instance.defaultJ5klsx.id}",
					"transit_router_name":        name,
					"transit_router_description": "rdktest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast":          "false",
						"cen_id":                     acctest.CHECKSET,
						"transit_router_name":        name,
						"transit_router_description": "rdktest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name":        name + "_update",
					"transit_router_description": "rdktestupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name":        name + "_update",
						"transit_router_description": "rdktestupdate",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap4512 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence4512(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultJ5klsx" {
  cen_instance_name = "rdktestname"
}


`, name)
}

// Case 全生命周期_副本1688188697619 3516
func TestAccAliCloudCenTransitRouter_basic3516(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap3516)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence3516)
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
					"support_multicast": "true",
					"cen_id":            "${alicloud_cen_instance.defaultqcUYl3.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast": "true",
						"cen_id":            acctest.CHECKSET,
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap3516 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence3516(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultqcUYl3" {
  cen_instance_name = "defaultqcUYl3"
}


`, name)
}

// Case 全生命周期 3483
func TestAccAliCloudCenTransitRouter_basic3483(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterMap3483)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTransitRouter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccen%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterBasicDependence3483)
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
					"support_multicast":          "false",
					"cen_id":                     "${alicloud_cen_instance.defaultJ5klsx.id}",
					"transit_router_name":        name,
					"transit_router_description": "rdktest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"support_multicast":          "false",
						"cen_id":                     acctest.CHECKSET,
						"transit_router_name":        name,
						"transit_router_description": "rdktest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_name":        name + "_update",
					"transit_router_description": "rdktestupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_name":        name + "_update",
						"transit_router_description": "rdktestupdate",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudCenTransitRouterMap3483 = map[string]string{
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"type":              acctest.CHECKSET,
	"region_id":         acctest.CHECKSET,
	"transit_router_id": acctest.CHECKSET,
}

func AliCloudCenTransitRouterBasicDependence3483(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultJ5klsx" {
  cen_instance_name = "rdktestname"
}


`, name)
}

// Test Cen TransitRouter. <<< Resource test cases, automatically generated.

// TestUnitCenTransitRouterDefaultRouteTableQuery exercises the
// ListTransitRouterRouteTables query behind the default_route_table_id
// attribute through the real RpcPostWithContext round trip — endpoint
// resolution, signing, pagination and error formatting included — against a
// local stub server, so the mock cannot be bypassed the way a tea-rpc
// DoRequest patch is (the route table query does not go through DoRequest).
func TestUnitCenTransitRouterDefaultRouteTableQuery(t *testing.T) {
	const transitRouterId = "MockTransitRouterId"
	routeTable := func(id, tableType string) map[string]interface{} {
		return map[string]interface{}{
			"TransitRouterRouteTableId":   id,
			"TransitRouterRouteTableType": tableType,
		}
	}

	t.Run("SystemOnly", func(t *testing.T) {
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			assert.Equal(t, "ListTransitRouterRouteTables", form.Get("Action"))
			assert.Equal(t, transitRouterId, form.Get("TransitRouterId"))
			assert.Equal(t, "System", form.Get("TransitRouterRouteTableType"))
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{routeTable("trt-system", "System")},
			})
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, err)
		assert.Equal(t, "trt-system", object["TransitRouterRouteTableId"])
	})

	t.Run("CustomAndSystemMixed", func(t *testing.T) {
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			// The System filter is applied server-side, but the scan must pick
			// the System entry even when a Custom one shares the page.
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{
					routeTable("trt-custom", "Custom"),
					routeTable("trt-system", "System"),
				},
			})
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, err)
		assert.Equal(t, "trt-system", object["TransitRouterRouteTableId"])
	})

	t.Run("CrossPageNextToken", func(t *testing.T) {
		var calls int
		var forwardedTokens []string
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			calls++
			switch calls {
			case 1:
				assert.Empty(t, form.Get("NextToken"))
				cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
					"TransitRouterRouteTables": []interface{}{routeTable("trt-custom", "Custom")},
					"NextToken":                "page-2",
				})
			case 2:
				forwardedTokens = append(forwardedTokens, form.Get("NextToken"))
				cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
					"TransitRouterRouteTables": []interface{}{routeTable("trt-system", "System")},
				})
			default:
				t.Errorf("unexpected extra request %d", calls)
			}
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, err)
		assert.Equal(t, "trt-system", object["TransitRouterRouteTableId"])
		assert.Equal(t, 2, calls)
		assert.Equal(t, []string{"page-2"}, forwardedTokens)
	})

	t.Run("EmptyList", func(t *testing.T) {
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{},
			})
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, object)
		assert.NotNil(t, err)
		assert.True(t, errs.IsProviderNotFound(err), "an empty route table list must surface the provider not-found error, got %s", err)
	})

	t.Run("NotAuthorized", func(t *testing.T) {
		var calls int
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			calls++
			cenTransitRouterUnitRespond(t, w, http.StatusForbidden, map[string]interface{}{
				"Code":       "Forbidden.RAM",
				"Message":    "The RAM policy denies the ListTransitRouterRouteTables operation.",
				"StatusCode": 403,
				"RequestId":  "MockRequestId",
			})
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, object)
		assert.NotNil(t, err)
		assert.False(t, errs.IsProviderNotFound(err), "a RAM denial must stay a real error so Read can classify it, got %s", err)
		// A denial is not throttling, so no retry attempt may follow.
		assert.Equal(t, 1, calls)
	})

	t.Run("EndlessPaginationTerminates", func(t *testing.T) {
		// A gateway that keeps serving a non-empty NextToken without ever
		// returning a System entry must not loop forever: the page cap turns
		// truncation into a real error rather than the not-found sentinel, so
		// Read surfaces it instead of silently degrading.
		var calls int
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			calls++
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{routeTable("trt-custom", "Custom")},
				"NextToken":                "more",
			})
		})
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(context.Background(), "MockCenId:"+transitRouterId)
		assert.Nil(t, object)
		assert.NotNil(t, err, "pagination without a System entry must terminate with an error")
		assert.False(t, errs.IsProviderNotFound(err), "truncated pagination must stay a real error, got %s", err)
		assert.Positive(t, calls)
	})

	t.Run("ExpiredContextFails", func(t *testing.T) {
		// A caller-supplied deadline (the Read lifecycle timeout) must stop
		// the scan with a real error instead of running to the page cap.
		client := cenTransitRouterUnitClient(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{routeTable("trt-custom", "Custom")},
				"NextToken":                "more",
			})
		})
		ctx, cancel := context.WithTimeout(context.Background(), 0)
		defer cancel()
		object, err := cen.NewCenServiceV2(client).DescribeCenTransitRouterDefaultRouteTable(ctx, "MockCenId:"+transitRouterId)
		assert.Nil(t, object)
		assert.NotNil(t, err, "an expired query budget must surface as an error")
		assert.False(t, errs.IsProviderNotFound(err), "an expired query budget must stay a real error, got %s", err)
	})
}

// TestUnitCenTransitRouterReadDefaultRouteTable covers the Read-side
// behavior of the default_route_table_id attribute: normal resolution, the
// RAM-denial and no-System-entry degradations, and the rule that any other
// API failure still fails the whole Read.
func TestUnitCenTransitRouterReadDefaultRouteTable(t *testing.T) {
	const resourceId = "MockCenId:MockTransitRouterId"

	t.Run("Normal", func(t *testing.T) {
		d := cenTransitRouterReadUnitData(t)
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{
					map[string]interface{}{
						"TransitRouterRouteTableId":   "trt-system",
						"TransitRouterRouteTableType": "System",
					},
				},
			})
		}))
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "trt-system", d.Get("default_route_table_id"))
		assert.Equal(t, "MockTransitRouterId", d.Get("transit_router_id"))
	})

	t.Run("NotAuthorizedDegrades", func(t *testing.T) {
		d := cenTransitRouterReadUnitData(t)
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusForbidden, map[string]interface{}{
				"Code":       "Forbidden.RAM",
				"Message":    "The RAM policy denies the ListTransitRouterRouteTables operation.",
				"StatusCode": 403,
				"RequestId":  "MockRequestId",
			})
		}))
		// First read with no prior value: the attribute stays empty.
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.Nil(t, err)
		assert.Empty(t, d.Get("default_route_table_id"))
		assert.Equal(t, resourceId, d.Id())
	})

	t.Run("NotAuthorizedPreservesPriorValue", func(t *testing.T) {
		// A RAM denial means the query could not run, not that the route
		// table vanished: a previously resolved default_route_table_id must
		// survive the Read instead of being silently cleared (R-ERR-02).
		d := cenTransitRouterReadUnitData(t)
		if err := d.Set("default_route_table_id", "trt-previous"); err != nil {
			t.Fatal(err)
		}
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusForbidden, map[string]interface{}{
				"Code":       "Forbidden.RAM",
				"Message":    "The RAM policy denies the ListTransitRouterRouteTables operation.",
				"StatusCode": 403,
				"RequestId":  "MockRequestId",
			})
		}))
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.Nil(t, err)
		assert.Equal(t, "trt-previous", d.Get("default_route_table_id"))
		assert.Equal(t, resourceId, d.Id())
	})

	t.Run("OtherErrorsFail", func(t *testing.T) {
		d := cenTransitRouterReadUnitData(t)
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusBadRequest, map[string]interface{}{
				"Code":       "InvalidParameter",
				"Message":    "The TransitRouterId parameter is invalid.",
				"StatusCode": 400,
				"RequestId":  "MockRequestId",
			})
		}))
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.NotNil(t, err)
		assert.Equal(t, resourceId, d.Id())
	})

	t.Run("NoSystemEntryDegrades", func(t *testing.T) {
		d := cenTransitRouterReadUnitData(t)
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{},
			})
		}))
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.Nil(t, err)
		assert.Empty(t, d.Get("default_route_table_id"))
		assert.Equal(t, resourceId, d.Id())
	})

	t.Run("NoSystemEntryClearsPriorValue", func(t *testing.T) {
		// A successful, complete list without a System entry is authoritative
		// absence, so the attribute is cleared even when it had a value.
		d := cenTransitRouterReadUnitData(t)
		if err := d.Set("default_route_table_id", "trt-previous"); err != nil {
			t.Fatal(err)
		}
		client := cenTransitRouterUnitClient(t, cenTransitRouterReadDispatch(t, func(w http.ResponseWriter, form url.Values) {
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouterRouteTables": []interface{}{},
			})
		}))
		err := cen.ResourceAliCloudCenTransitRouterRead(d, client)
		assert.Nil(t, err)
		assert.Empty(t, d.Get("default_route_table_id"))
		assert.Equal(t, resourceId, d.Id())
	})
}

// cenTransitRouterReadUnitData builds the resource data of one managed
// transit router for a Read-level unit test.
func cenTransitRouterReadUnitData(t *testing.T) *schema.ResourceData {
	t.Helper()
	p := acctest.Provider.ResourcesMap
	d, err := schema.InternalMap(p["alicloud_cen_transit_router"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.SetId("MockCenId:MockTransitRouterId")
	return d
}

// cenTransitRouterReadDispatch serves the ListTransitRouters half of a
// Read round trip and delegates ListTransitRouterRouteTables to routeTables.
func cenTransitRouterReadDispatch(t *testing.T, routeTables func(http.ResponseWriter, url.Values)) func(http.ResponseWriter, url.Values) {
	return func(w http.ResponseWriter, form url.Values) {
		switch form.Get("Action") {
		case "ListTransitRouters":
			cenTransitRouterUnitRespond(t, w, http.StatusOK, map[string]interface{}{
				"TransitRouters": []interface{}{
					map[string]interface{}{
						"Status":                   "Active",
						"TransitRouterDescription": "transit_router_description",
						"TransitRouterName":        "transit_router_name",
						"Type":                     "Enterprise",
						"TransitRouterId":          "MockTransitRouterId",
						"CenId":                    "MockCenId",
						"RegionId":                 "cn-hangzhou",
						"CreationTime":             "2026-01-01T00:00:00Z",
						"SupportMulticast":         false,
					},
				},
			})
		case "ListTransitRouterRouteTables":
			routeTables(w, form)
		default:
			t.Errorf("unexpected Cen action %s", form.Get("Action"))
		}
	}
}

// cenTransitRouterUnitClient serves a per-action stub for Cen RPC calls so
// unit tests run the real RpcPost and RpcPostWithContext round trips without
// cloud credentials. The handler receives the merged query and form
// parameters of every request, dispatching on the Action field.
func cenTransitRouterUnitClient(t *testing.T, handler func(http.ResponseWriter, url.Values)) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
		}
		handler(w, r.Form)
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Route the tea-rpc ListTransitRouters call and the context aware
	// ListTransitRouterRouteTables call to the same stub server.
	endpoints.Store("cbn", endpoint)
	return client
}

// cenTransitRouterUnitRespond writes one stub response as JSON.
func cenTransitRouterUnitRespond(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encoding response: %s", err)
	}
}
