package vpc_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_vpc_traffic_mirror_filter",
		&resource.Sweeper{
			Name: "alicloud_vpc_traffic_mirror_filter",
			F:    testSweepVPCTrafficMirrorFilter,
		})
}

func testSweepVPCTrafficMirrorFilter(region string) error {
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "ListTrafficMirrorFilters"
	request := map[string]interface{}{}

	request["MaxResults"] = helper.PageSizeLarge
	request["RegionId"] = client.RegionId

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			log.Printf("[ERROR] %s get an error: %#v", action, err)
			return nil
		}

		resp, err := jsonpath.Get("$.TrafficMirrorFilters", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return formatErr
		}
		if totalCount != 0 && err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.TrafficMirrorFilters", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			if !sweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(item["TrafficMirrorFilterName"].(string)), strings.ToLower(prefix)) {
						skip = false
					}
				}
				if skip {
					log.Printf("[INFO] Skipping VPC Traffic Mirror Filter: %s", item["TrafficMirrorFilterName"].(string))
					continue
				}
			}
			action := "DeleteTrafficMirrorFilter"
			request := map[string]interface{}{
				"TrafficMirrorFilterId": item["TrafficMirrorFilterId"],
			}
			request["RegionId"] = client.RegionId
			_, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete VPC Traffic Mirror Filter (%s): %s", item["TrafficMirrorFilterName"].(string), err)
			}
			log.Printf("[INFO] Delete VPC Traffic Mirror Filter success: %s ", item["TrafficMirrorFilterName"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

// lintignore: R001
func TestUnitAliCloudVPCTrafficMirrorFilter(t *testing.T) {
	p := Provider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_vpc_traffic_mirror_filter"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_vpc_traffic_mirror_filter"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"traffic_mirror_filter_description": "traffic_mirror_filter_description",
		"traffic_mirror_filter_name":        "traffic_mirror_filter_name",
		"dry_run":                           false,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)

	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"TrafficMirrorFilters": []interface{}{
			map[string]interface{}{
				"EgressRules": []interface{}{
					map[string]interface{}{
						"TrafficMirrorFilterId": "MockId",
					},
				},
				"IngressRules": []interface{}{
					map[string]interface{}{
						"TrafficMirrorFilterId": "MockId",
					},
				},
				"TrafficMirrorFilterDescription": "traffic_mirror_filter_description",
				"TrafficMirrorFilterName":        "traffic_mirror_filter_name",
				"TrafficMirrorFilterStatus":      "Created",
				"TrafficMirrorFilterId":          "MockId",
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
			result["TrafficMirrorFilterId"] = "MockId"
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
		"ReadListTrafficMirrorFiltersNotFound": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"TrafficMirrorFilters": []interface{}{},
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudVpcTrafficMirrorFilterCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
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
		err := resourceAliCloudVpcTrafficMirrorFilterCreate(d, rawClient)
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
		err := resourceAliCloudVpcTrafficMirrorFilterCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint(ReadMockResponse["TrafficMirrorFilterId"]))

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAliCloudVpcTrafficMirrorFilterUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTrafficMirrorFilterAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"traffic_mirror_filter_description", "traffic_mirror_filter_name", "dry_run"} {
			switch p["alicloud_vpc_traffic_mirror_filter"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_traffic_mirror_filter"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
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
		err := resourceAliCloudVpcTrafficMirrorFilterUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTrafficMirrorFilterAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"traffic_mirror_filter_description", "traffic_mirror_filter_name", "dry_run"} {
			switch p["alicloud_vpc_traffic_mirror_filter"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_traffic_mirror_filter"].Schema).Data(nil, diff)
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
		err := resourceAliCloudVpcTrafficMirrorFilterUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudVpcTrafficMirrorFilterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("IncorrectStatus.TrafficMirrorFilter")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudVpcTrafficMirrorFilterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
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
		err := resourceAliCloudVpcTrafficMirrorFilterDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteNonRetryableMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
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
		err := resourceAliCloudVpcTrafficMirrorFilterDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("ReadListTrafficMirrorFiltersNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["ReadListTrafficMirrorFiltersNotFound"]("")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudVpcTrafficMirrorFilterRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	// Read
	t.Run("ReadListTrafficMirrorFiltersAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudVpcTrafficMirrorFilterRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

}

// Test Vpc TrafficMirrorFilter. >>> Resource test cases, automatically generated.
// Case 3160
func TestAccAliCloudVpcTrafficMirrorFilter_basic3160(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_traffic_mirror_filter.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVpcTrafficMirrorFilterMap3160)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcTrafficMirrorFilter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpctrafficmirrorfilter%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVpcTrafficMirrorFilterBasicDependence3160)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_description": name,
					}),
				),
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

func TestAccAliCloudVpcTrafficMirrorFilter_ruleOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_traffic_mirror_filter.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVpcTrafficMirrorFilterMap3160)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcTrafficMirrorFilter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpctrafficmirrorfilter%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVpcTrafficMirrorFilterBasicDependence3160)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ingress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.1.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.2.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "2",
						},
					},
					"egress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.1.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.2.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "2",
						},
					},
				}),
				Check: testAccCheck(map[string]string{
					"ingress_rules.#": "2",
					"egress_rules.#":  "2",
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ingress_rules": []map[string]interface{}{
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.2.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.1.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "1",
						},
					},
				}),
				Check: testAccCheck(map[string]string{
					"ingress_rules.#": "2",
					"egress_rules.#":  "2",
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"egress_rules": []map[string]interface{}{
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.2.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.1.0.0/16",
							"destination_cidr_block": "10.3.0.0/16",
							"priority":               "1",
						},
					},
				}),
				Check: testAccCheck(map[string]string{
					"ingress_rules.#": "2",
					"egress_rules.#":  "2",
				}),
			},
		},
	})
}

func TestAccAliCloudVpcTrafficMirrorFilter_basic3166(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_traffic_mirror_filter.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVpcTrafficMirrorFilterMap3160)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcTrafficMirrorFilter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpctrafficmirrorfilter%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVpcTrafficMirrorFilterBasicDependence3160)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ingress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ICMP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "3",
						},
						{
							"action":                 "drop",
							"protocol":               "58",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "4",
						},
						{
							"action":                 "accept",
							"protocol":               "TCP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "5",
						},
						{
							"action":                 "drop",
							"protocol":               "TCP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "6",
						},
						{
							"action":                 "accept",
							"protocol":               "UDP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "7",
						},
						{
							"action":                 "drop",
							"protocol":               "UDP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "8",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ingress_rules.#": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_description": name,
					}),
				),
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

func TestAccAliCloudVpcTrafficMirrorFilter_basic3168(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_traffic_mirror_filter.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVpcTrafficMirrorFilterMap3160)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcTrafficMirrorFilter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpctrafficmirrorfilter%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVpcTrafficMirrorFilterBasicDependence3160)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"egress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ICMP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "3",
						},
						{
							"action":                 "drop",
							"protocol":               "58",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "4",
						},
						{
							"action":                 "accept",
							"protocol":               "TCP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "5",
						},
						{
							"action":                 "drop",
							"protocol":               "TCP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "6",
						},
						{
							"action":                 "accept",
							"protocol":               "UDP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "7",
						},
						{
							"action":                 "drop",
							"protocol":               "UDP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "8",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"egress_rules.#": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_description": name,
					}),
				),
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

func TestAccAliCloudVpcTrafficMirrorFilter_basic3160_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_traffic_mirror_filter.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVpcTrafficMirrorFilterMap3160)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcTrafficMirrorFilter")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpctrafficmirrorfilter%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVpcTrafficMirrorFilterBasicDependence3160)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_mirror_filter_name":        name,
					"traffic_mirror_filter_description": name,
					"resource_group_id":                 "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"ingress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "-1/-1",
							"destination_port_range": "-1/-1",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "-1/-1",
							"destination_port_range": "-1/-1",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ICMP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "-1/-1",
							"destination_port_range": "-1/-1",
							"priority":               "3",
						},
						{
							"action":                 "drop",
							"protocol":               "58",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "-1/-1",
							"destination_port_range": "-1/-1",
							"priority":               "4",
						},
						{
							"action":                 "accept",
							"protocol":               "TCP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "5",
						},
						{
							"action":                 "drop",
							"protocol":               "TCP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "6",
						},
						{
							"action":                 "accept",
							"protocol":               "UDP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "7",
						},
						{
							"action":                 "drop",
							"protocol":               "UDP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "8",
						},
					},
					"egress_rules": []map[string]interface{}{
						{
							"action":                 "accept",
							"protocol":               "ALL",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "1",
						},
						{
							"action":                 "drop",
							"protocol":               "ALL",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "2",
						},
						{
							"action":                 "accept",
							"protocol":               "ICMP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"priority":               "3",
						},
						{
							"action":                 "drop",
							"protocol":               "58",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"priority":               "4",
						},
						{
							"action":                 "accept",
							"protocol":               "TCP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "5",
						},
						{
							"action":                 "drop",
							"protocol":               "TCP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "6",
						},
						{
							"action":                 "accept",
							"protocol":               "UDP",
							"ip_version":             "IPv4",
							"source_cidr_block":      "10.0.0.0/8",
							"destination_cidr_block": "10.0.0.0/10",
							"source_port_range":      "80/80",
							"destination_port_range": "80/80",
							"priority":               "7",
						},
						{
							"action":                 "drop",
							"protocol":               "UDP",
							"ip_version":             "IPv6",
							"source_cidr_block":      "2a05:1b20:6c2e:9f00::/58",
							"destination_cidr_block": "2a05:1b20:6c2e:9f00::/58",
							"source_port_range":      "82/82",
							"destination_port_range": "82/82",
							"priority":               "8",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_mirror_filter_name":        name,
						"traffic_mirror_filter_description": name,
						"resource_group_id":                 acctest.CHECKSET,
						"ingress_rules.#":                   "8",
						"egress_rules.#":                    "8",
						"tags.%":                            "2",
						"tags.Created":                      "TF",
						"tags.For":                          "Test",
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

var AliCloudVpcTrafficMirrorFilterMap3160 = map[string]string{
	"resource_group_id": acctest.CHECKSET,
	"status":            acctest.CHECKSET,
}

func AliCloudVpcTrafficMirrorFilterBasicDependence3160(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
}
`, name)
}

// Test Vpc TrafficMirrorFilter. <<< Resource test cases, automatically generated.
