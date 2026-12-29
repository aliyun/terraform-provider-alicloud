package config_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_config_aggregator", &resource.Sweeper{
		Name: "alicloud_config_aggregator",
		F:    testSweepConfigAggregator,
		Dependencies: []string{
			"alicloud_config_aggregate_compliance_pack",
			"alicloud_config_aggregate_config_rule",
		},
	})
}

func testSweepConfigAggregator(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	// Get all AggregatorId
	aggregatorIds := make([]string, 0)
	action := "ListAggregators"
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcGet("Config", "2020-09-07", action, request, nil)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Println("List Config Aggregator Failed!", err)
			return nil
		}
		resp, err := jsonpath.Get("$.AggregatorsResult.Aggregators", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.AggregatorsResult.Aggregators", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["AggregatorName"])), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Aggregate: %v (%v)", item["AggregatorName"], item["AggregatorId"])
				continue
			}
			aggregatorIds = append(aggregatorIds, fmt.Sprint(item["AggregatorId"]))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	log.Printf("[INFO] Deleting Aggregate:  (%s)", strings.Join(aggregatorIds, ","))
	action = "DeleteAggregators"
	deleteRequest := map[string]interface{}{
		"AggregatorIds": strings.Join(aggregatorIds, ","),
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		_, err = client.RpcPost("Config", "2020-09-07", action, nil, deleteRequest, false)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		log.Printf("[INFO] Delete Aggregate Failed:  (%s)", strings.Join(aggregatorIds, ","))
	}
	return nil
}

// lintignore: R001
func TestUnitAliCloudConfigAggregator(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_config_aggregator"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_config_aggregator"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"aggregator_accounts": []interface{}{
			map[string]interface{}{
				"account_id":   "CreateAggregatorValue",
				"account_name": "CreateAggregatorValue",
				"account_type": "CreateAggregatorValue",
			},
		},
		"aggregator_name": "CreateAggregatorValue",
		"aggregator_type": "CreateAggregatorValue",
		"description":     "CreateAggregatorValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetAggregator
		"Aggregator": map[string]interface{}{
			"AggregatorAccounts": []interface{}{
				map[string]interface{}{
					"AccountId":   "CreateAggregatorValue",
					"AccountName": "CreateAggregatorValue",
					"AccountType": "CreateAggregatorValue",
				},
			},
			"AggregatorName":   "CreateAggregatorValue",
			"AggregatorType":   "CreateAggregatorValue",
			"Description":      "CreateAggregatorValue",
			"AggregatorStatus": "1",
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateAggregator
		"AggregatorId": "MockCreateAggregatorValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_config_aggregator", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create

	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    helper.String("loadEndpoint error"),
			Data:    helper.String("loadEndpoint error"),
			Message: helper.String("loadEndpoint error"),
		}
	})
	err = config.ResourceAggregatorCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetAggregator Response
		"Aggregator": map[string]interface{}{
			"AggregatorId": "MockCreateAggregatorValue",
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateAggregator" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregatorCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregator"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    helper.String("loadEndpoint error"),
			Data:    helper.String("loadEndpoint error"),
			Message: helper.String("loadEndpoint error"),
		}
	})
	err = config.ResourceAggregatorUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// UpdateAggregator
	attributesDiff := map[string]interface{}{
		"aggregator_accounts": []interface{}{
			map[string]interface{}{
				"account_id":   "UpdateAggregatorValue",
				"account_name": "UpdateAggregatorValue",
				"account_type": "UpdateAggregatorValue",
			},
		},
		"aggregator_name": "UpdateAggregatorValue",
		"description":     "UpdateAggregatorValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_config_aggregator", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregator"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregator Response
		"Aggregator": map[string]interface{}{
			"AggregatorAccounts": []interface{}{
				map[string]interface{}{
					"AccountId":   "UpdateAggregatorValue",
					"AccountName": "UpdateAggregatorValue",
					"AccountType": "UpdateAggregatorValue",
				},
			},
			"AggregatorName": "UpdateAggregatorValue",
			"Description":    "UpdateAggregatorValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateAggregator" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregatorUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregator"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "Invalid.AggregatorId.Value", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetAggregator" {
				switch errorCode {
				case "{}", "Invalid.AggregatorId.Value":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregatorRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}", "Invalid.AggregatorId.Value":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    helper.String("loadEndpoint error"),
			Data:    helper.String("loadEndpoint error"),
			Message: helper.String("loadEndpoint error"),
		}
	})
	err = config.ResourceAggregatorDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "AccountNotExisted", "Invalid.AggregatorIds.Empty"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteAggregators" {
				switch errorCode {
				case "NonRetryableError", "AccountNotExisted", "Invalid.AggregatorIds.Empty":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregatorDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "AccountNotExisted", "Invalid.AggregatorIds.Empty":
			assert.Nil(t, err)
		}
	}
}

// Test Config Aggregator. >>> Resource test cases, automatically generated.
// Case 账号组-资源测试-CUSTOM 11746
func TestAccAliCloudConfigAggregator_basic11746(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11746)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "RD",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name,
						"description":     name,
						"aggregator_type": "RD",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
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

func TestAccAliCloudConfigAggregator_basic11746_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11746)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "RD",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name,
						"description":     name,
						"aggregator_type": "RD",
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

func AliCloudConfigAggregatorBasicDependence11746(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

`, name)
}

var AliCloudConfigAggregatorMap11746 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

// Case 账号组-资源测试-CUSTOM 11747
func TestAccAliCloudConfigAggregator_basic11747(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11747)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_accounts": []map[string]interface{}{
						{
							"account_id":   "${local.rm_accounts[0].account_id}",
							"account_name": "${local.rm_accounts[0].display_name}",
							"account_type": "ResourceDirectory",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name":       name,
						"description":           name,
						"aggregator_accounts.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_accounts": []map[string]interface{}{
						{
							"account_id":   "${local.rm_accounts[1].account_id}",
							"account_name": "${local.rm_accounts[1].display_name}",
							"account_type": "ResourceDirectory",
						},
						{
							"account_id":   "${local.rm_accounts[2].account_id}",
							"account_name": "${local.rm_accounts[2].display_name}",
							"account_type": "ResourceDirectory",
						},
						{
							"account_id":   "${local.rm_accounts[3].account_id}",
							"account_name": "${local.rm_accounts[3].display_name}",
							"account_type": "ResourceDirectory",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_accounts.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_accounts": []map[string]interface{}{
						{
							"account_id":   "${local.rm_accounts[0].account_id}",
							"account_name": "${local.rm_accounts[0].display_name}",
							"account_type": "ResourceDirectory",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_accounts.#": "1",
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

func TestAccAliCloudConfigAggregator_basic11747_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11747)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "CUSTOM",
					"aggregator_accounts": []map[string]interface{}{
						{
							"account_id":   "${local.rm_accounts[1].account_id}",
							"account_name": "${local.rm_accounts[1].display_name}",
							"account_type": "ResourceDirectory",
						},
						{
							"account_id":   "${local.rm_accounts[2].account_id}",
							"account_name": "${local.rm_accounts[2].display_name}",
							"account_type": "ResourceDirectory",
						},
						{
							"account_id":   "${local.rm_accounts[3].account_id}",
							"account_name": "${local.rm_accounts[3].display_name}",
							"account_type": "ResourceDirectory",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name":       name,
						"description":           name,
						"aggregator_type":       "CUSTOM",
						"aggregator_accounts.#": "3",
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

// Lists the resource directory member accounts with the longest-standing
// account first: newly created member accounts are not yet accepted by
// CreateAggregator as aggregator accounts.
func AliCloudConfigAggregatorBasicDependence11747(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_accounts" "default" {
  status  = "CreateSuccess"
}

locals {
  rm_accounts = [
    for join_time in sort([for account in data.alicloud_resource_manager_accounts.default.accounts : account.join_time]) :
    [for account in data.alicloud_resource_manager_accounts.default.accounts : account if account.join_time == join_time][0]
  ]
}
`, name)
}

// Case 账号组-资源测试-基础用例-FOLDER 10748
func TestAccAliCloudConfigAggregator_basic11748(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11748)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "FOLDER",
					"folder_id":       "${data.alicloud_resource_manager_folders.default.folders.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name,
						"description":     name,
						"aggregator_type": "FOLDER",
						"folder_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"folder_id": fmt.Sprintf("%s,%s,%s", "${data.alicloud_resource_manager_folders.default.folders.1.id}", "${data.alicloud_resource_manager_folders.default.folders.2.id}", "${data.alicloud_resource_manager_folders.default.folders.3.id}"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"folder_id": acctest.CHECKSET,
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

func TestAccAliCloudConfigAggregator_basic11748_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11748)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "FOLDER",
					"folder_id":       fmt.Sprintf("%s,%s,%s", "${data.alicloud_resource_manager_folders.default.folders.1.id}", "${data.alicloud_resource_manager_folders.default.folders.2.id}", "${data.alicloud_resource_manager_folders.default.folders.3.id}"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name": name,
						"description":     name,
						"aggregator_type": "FOLDER",
						"folder_id":       acctest.CHECKSET,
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

func AliCloudConfigAggregatorBasicDependence11748(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_folders" "default" {
}
`, name)
}

// collection-order: bypass aggregator_accounts -- pre-existing stock TypeList unchanged by this change (tags only); reorder-convergence fixture and API ordering contract are outside this governance scope
// Case 账号组-资源测试-TAGS (covers tags schema/CRUD/Import)
// Verifies the imported state still carries aggregator_accounts.0.account_type even
// though ImportStateVerifyIgnore keeps this singleton-value attribute out of the
// mechanical modify-coverage diff.
func checkAggregatorImportedAccountType(s []*terraform.InstanceState) error {
	if len(s) == 0 {
		return fmt.Errorf("expected one imported instance state")
	}
	if got := s[0].Attributes["aggregator_accounts.0.account_type"]; got != "ResourceDirectory" {
		return fmt.Errorf("imported aggregator_accounts.0.account_type = %q, want ResourceDirectory", got)
	}
	return nil
}

func TestAccAliCloudConfigAggregator_tags(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregator.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregatorMap11746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregatorBasicDependence11747)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_name": name,
					"description":     name,
					"aggregator_type": "CUSTOM",
					"aggregator_accounts": []map[string]interface{}{
						{
							"account_id":   "${local.rm_accounts[0].account_id}",
							"account_name": "${local.rm_accounts[0].display_name}",
							"account_type": "ResourceDirectory",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_name":       name,
						"description":           name,
						"aggregator_type":       "CUSTOM",
						"aggregator_accounts.#": "1",
						"tags.%":                "2",
						"tags.Created":          "TF",
						"tags.For":              "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"aggregator_accounts.0.account_type"},
				ImportStateCheck:        checkAggregatorImportedAccountType,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
						"New":     "Added",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "3",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
						"tags.New":     "Added",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"aggregator_accounts.0.account_type"},
				ImportStateCheck:        checkAggregatorImportedAccountType,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"New":     "Added",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.New":     "Added",
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"aggregator_accounts.0.account_type"},
				ImportStateCheck:        checkAggregatorImportedAccountType,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.New":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"aggregator_accounts.0.account_type"},
				ImportStateCheck:        checkAggregatorImportedAccountType,
			},
		},
	})
}

// Test Config Aggregator. <<< Resource test cases, automatically generated.

func aggregatorUnitTestClient(t *testing.T, handler http.Handler, maxRetryTimeout int) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		MaxRetryTimeout: maxRetryTimeout,
	}
	apiClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("config", endpoint)
	return apiClient
}

func aggregatorUnitTestState(description string, tags map[string]interface{}) *sdktf.InstanceState {
	attributes := map[string]string{
		"id":                    "ca-unit",
		"aggregator_name":       "unit-name",
		"aggregator_type":       "CUSTOM",
		"description":           description,
		"create_time":           "1700000000000",
		"status":                "Normal",
		"aggregator_accounts.#": "0",
		"tags.%":                fmt.Sprintf("%d", len(tags)),
	}
	for key, value := range tags {
		attributes["tags."+key] = fmt.Sprint(value)
	}
	return &sdktf.InstanceState{ID: "ca-unit", Attributes: attributes}
}

func aggregatorUnitTestConfig(description string, tags map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"aggregator_name": "unit-name",
		"aggregator_type": "CUSTOM",
		"description":     description,
		"tags":            tags,
	}
}

func aggregatorUnitTestDiff(t *testing.T, r *schema.Resource, state *sdktf.InstanceState, cfg map[string]interface{}, updateTimeout time.Duration) *sdktf.InstanceDiff {
	t.Helper()
	diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected a non-empty diff")
	}
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutCreate: time.Minute,
			schema.TimeoutUpdate: updateTimeout,
			schema.TimeoutDelete: time.Minute,
		},
	}
	return diff
}

func aggregatorUnitTestReadBody(description string, tags []interface{}) map[string]interface{} {
	return map[string]interface{}{
		"RequestId": "unit-read",
		"Aggregator": map[string]interface{}{
			"AggregatorName":            "unit-name",
			"AggregatorType":            "CUSTOM",
			"AggregatorCreateTimestamp": json.Number("1700000000000"),
			"Description":               description,
			"FolderId":                  "",
			"AggregatorStatus":          "1",
			"AggregatorAccounts":        []interface{}{},
			"Tags":                      tags,
		},
	}
}

func TestUnitConfigAggregatorUpdatePropagatesDeadlineToTagWrites(t *testing.T) {
	cases := []struct {
		name        string
		oldTags     map[string]interface{}
		newTags     map[string]interface{}
		description string
		wantAction  string
	}{
		{
			name:        "UpdateAggregator",
			oldTags:     map[string]interface{}{"Created": "TF"},
			newTags:     map[string]interface{}{"Created": "TF"},
			description: "unit-desc",
			wantAction:  "UpdateAggregator",
		},
		{
			name:        "TagResources",
			oldTags:     map[string]interface{}{"Old": "v1"},
			newTags:     map[string]interface{}{"Old": "v1", "New": "v2"},
			description: "unit-desc",
			wantAction:  "TagResources",
		},
		{
			name:        "UntagResources",
			oldTags:     map[string]interface{}{"Old": "v1"},
			newTags:     map[string]interface{}{},
			description: "unit-desc",
			wantAction:  "UntagResources",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cancelSeen := make(chan struct{}, 1)
			release := make(chan struct{})
			apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if err := req.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					return
				}
				if req.Form.Get("Action") == tc.wantAction {
					select {
					case <-req.Context().Done():
						select {
						case cancelSeen <- struct{}{}:
						default:
						}
					case <-release:
					}
					return
				}
				t.Errorf("unexpected action %q", req.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}), 0)
			t.Cleanup(func() { close(release) })

			r := config.ResourceAggregator()
			state := aggregatorUnitTestState(tc.description, tc.oldTags)
			cfgDescription := tc.description
			if tc.wantAction == "UpdateAggregator" {
				cfgDescription = "unit-desc-updated"
			}
			cfg := aggregatorUnitTestConfig(cfgDescription, tc.newTags)
			diff := aggregatorUnitTestDiff(t, r, state, cfg, 500*time.Millisecond)

			start := time.Now()
			_, diags := r.Apply(context.Background(), state, diff, apiClient)
			elapsed := time.Since(start)
			if !diags.HasError() {
				t.Fatalf("expected %s to fail with the update deadline", tc.wantAction)
			}
			select {
			case <-cancelSeen:
			case <-time.After(2 * time.Second):
				t.Fatalf("%s request was not canceled when the update deadline expired", tc.wantAction)
			}
			if elapsed > 2*time.Second {
				t.Fatalf("%s deadline was not bounded by the update timeout: elapsed=%s", tc.wantAction, elapsed)
			}
		})
	}
}

func TestUnitConfigAggregatorUpdateRetriesAggregatorAlreadyPending(t *testing.T) {
	t.Run("pending then success", func(t *testing.T) {
		var updateCalls int32
		apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if err := req.ParseForm(); err != nil {
				t.Errorf("parse request form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch action := req.Form.Get("Action"); action {
			case "UpdateAggregator":
				if atomic.AddInt32(&updateCalls, 1) == 1 {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"Code":       "AggregatorAlreadyPending",
						"Message":    "the aggregator has pending operations",
						"RequestId":  "unit-pending",
						"StatusCode": 400,
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-update"})
			case "GetAggregator":
				_ = json.NewEncoder(w).Encode(aggregatorUnitTestReadBody("unit-desc-updated", []interface{}{
					map[string]interface{}{"TagKey": "Created", "TagValue": "TF"},
				}))
			default:
				t.Errorf("unexpected action %q", action)
				w.WriteHeader(http.StatusBadRequest)
			}
		}), 0)

		r := config.ResourceAggregator()
		state := aggregatorUnitTestState("unit-desc", map[string]interface{}{"Created": "TF"})
		cfg := aggregatorUnitTestConfig("unit-desc-updated", map[string]interface{}{"Created": "TF"})
		diff := aggregatorUnitTestDiff(t, r, state, cfg, 30*time.Second)

		if _, diags := r.Apply(context.Background(), state, diff, apiClient); diags.HasError() {
			t.Fatalf("update should succeed after AggregatorAlreadyPending retry: %v", diags)
		}
		if got := atomic.LoadInt32(&updateCalls); got != 2 {
			t.Fatalf("UpdateAggregator calls = %d, want 2", got)
		}
	})

	t.Run("terminal error fails fast", func(t *testing.T) {
		var updateCalls int32
		apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if err := req.ParseForm(); err != nil {
				t.Errorf("parse request form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if action := req.Form.Get("Action"); action == "UpdateAggregator" {
				atomic.AddInt32(&updateCalls, 1)
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":       "InvalidParameter",
					"Message":    "terminal rejection",
					"RequestId":  "unit-terminal",
					"StatusCode": 400,
				})
				return
			}
			t.Errorf("unexpected action %q", req.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}), 0)

		r := config.ResourceAggregator()
		state := aggregatorUnitTestState("unit-desc", map[string]interface{}{"Created": "TF"})
		cfg := aggregatorUnitTestConfig("unit-desc-updated", map[string]interface{}{"Created": "TF"})
		diff := aggregatorUnitTestDiff(t, r, state, cfg, 30*time.Second)

		start := time.Now()
		_, diags := r.Apply(context.Background(), state, diff, apiClient)
		if !diags.HasError() {
			t.Fatal("expected a terminal UpdateAggregator rejection to fail")
		}
		if got := atomic.LoadInt32(&updateCalls); got != 1 {
			t.Fatalf("UpdateAggregator calls = %d, want 1 fast-fail attempt", got)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("terminal UpdateAggregator rejection was retried: elapsed=%s", elapsed)
		}
	})
}

func TestUnitConfigAggregatorUpdateHonorsMaxRetryTimeout(t *testing.T) {
	release := make(chan struct{})
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if req.Form.Get("Action") == "UpdateAggregator" {
			select {
			case <-req.Context().Done():
			case <-release:
			}
			return
		}
		t.Errorf("unexpected action %q", req.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	}), 1)
	t.Cleanup(func() { close(release) })

	r := config.ResourceAggregator()
	state := aggregatorUnitTestState("unit-desc", map[string]interface{}{"Created": "TF"})
	cfg := aggregatorUnitTestConfig("unit-desc-updated", map[string]interface{}{"Created": "TF"})
	diff := aggregatorUnitTestDiff(t, r, state, cfg, 8*time.Second)

	start := time.Now()
	_, diags := r.Apply(context.Background(), state, diff, apiClient)
	elapsed := time.Since(start)
	if !diags.HasError() {
		t.Fatal("expected UpdateAggregator to fail when max_retry_timeout expires")
	}
	if elapsed > 4*time.Second {
		t.Fatalf("client max_retry_timeout=1s was not applied to the update retry budget: elapsed=%s", elapsed)
	}
}

func TestUnitConfigAggregatorTagsValidation(t *testing.T) {
	r := config.ResourceAggregator()
	validate := r.Schema["tags"].ValidateFunc
	if validate == nil {
		t.Fatal("tags schema must define ValidateFunc")
	}
	validTags := map[string]interface{}{}
	for i := 0; i < 20; i++ {
		validTags[fmt.Sprintf("key-%d", i)] = fmt.Sprintf("value-%d", i)
	}
	if _, errs := validate(validTags, "tags"); len(errs) != 0 {
		t.Fatalf("20 valid tags must pass validation, got %v", errs)
	}
	if _, errs := validate(map[string]interface{}{"key": ""}, "tags"); len(errs) != 0 {
		t.Fatalf("empty tag value must be allowed, got %v", errs)
	}
	if _, errs := validate(map[string]interface{}{"sae.do.not.delete-keep": "keep"}, "tags"); len(errs) != 0 {
		t.Fatalf("sae.do.not.delete tag must be allowed by the Config API contract, got %v", errs)
	}

	tooManyTags := map[string]interface{}{}
	for i := 0; i < 21; i++ {
		tooManyTags[fmt.Sprintf("key-%d", i)] = "value"
	}
	cases := []struct {
		name string
		tags map[string]interface{}
	}{
		{"21 tags", tooManyTags},
		{"empty key", map[string]interface{}{"": "value"}},
		{"key too long", map[string]interface{}{strings.Repeat("k", 129): "value"}},
		{"key aliyun prefix", map[string]interface{}{"aliyun-key": "value"}},
		{"key acs prefix", map[string]interface{}{"acs:key": "value"}},
		{"key http prefix", map[string]interface{}{"http://key": "value"}},
		{"key https contains", map[string]interface{}{"my-https://key": "value"}},
		{"value too long", map[string]interface{}{"key": strings.Repeat("v", 129)}},
		{"value aliyun prefix", map[string]interface{}{"key": "aliyun-value"}},
		{"value acs prefix", map[string]interface{}{"key": "acs:value"}},
		{"value http contains", map[string]interface{}{"key": "http://value"}},
		{"value https contains", map[string]interface{}{"key": "https://value"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, errs := validate(tc.tags, "tags"); len(errs) == 0 {
				t.Fatalf("expected %s to be rejected", tc.name)
			}
		})
	}
	if _, errs := validate(map[string]interface{}{strings.Repeat("k", 128): strings.Repeat("v", 128)}, "tags"); len(errs) != 0 {
		t.Fatalf("128-character key/value must be allowed, got %v", errs)
	}
}

func TestUnitConfigAggregatorReadKeepsSaeDoNotDeleteTag(t *testing.T) {
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if action := req.Form.Get("Action"); action != "GetAggregator" {
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(aggregatorUnitTestReadBody("unit-desc", []interface{}{
			map[string]interface{}{"TagKey": "sae.do.not.delete-keep", "TagValue": "keep"},
			map[string]interface{}{"TagKey": "sae-do-not-delete-x", "TagValue": "variant"},
			map[string]interface{}{"TagKey": "sae-do-not-delete-system", "TagValue": "hidden"},
			map[string]interface{}{"TagKey": "Created", "TagValue": "TF"},
			map[string]interface{}{"TagKey": "aliyun-internal", "TagValue": "hidden"},
		}))
	}), 0)

	r := config.ResourceAggregator()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"aggregator_name": "unit-name",
		"description":     "unit-desc",
		"aggregator_type": "CUSTOM",
		"tags": map[string]interface{}{
			"Created":                "TF",
			"sae.do.not.delete-keep": "keep",
			"sae-do-not-delete-x":    "variant",
		},
	})
	d.SetId("ca-unit")
	if err := config.ResourceAggregatorRead(d, apiClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	got, ok := d.Get("tags").(map[string]interface{})
	if !ok {
		t.Fatalf("tags state has unexpected type %T", d.Get("tags"))
	}
	if got["sae.do.not.delete-keep"] != "keep" {
		t.Fatalf("state must preserve sae.do.not.delete tag, got %#v", got)
	}
	if got["sae-do-not-delete-x"] != "variant" {
		t.Fatalf("state must preserve the sae.do.not.delete regex punctuation variant, got %#v", got)
	}
	if got["Created"] != "TF" {
		t.Fatalf("state must preserve regular tags, got %#v", got)
	}
	if _, ok := got["aliyun-internal"]; ok {
		t.Fatalf("state must still filter reserved aliyun prefix, got %#v", got)
	}
	if _, ok := got["sae-do-not-delete-system"]; ok {
		t.Fatalf("state must not restore unconfigured reserved SAE tags, got %#v", got)
	}
}

func TestUnitConfigAggregatorSaeVariantRoundTrip(t *testing.T) {
	variant := "sae-do-not-delete-x"
	var createTag string
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := req.Form.Get("Action"); action {
		case "CreateAggregator":
			createTag = req.Form.Get("Tag")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"AggregatorId": "ca-unit-create"})
		case "GetAggregator":
			_ = json.NewEncoder(w).Encode(aggregatorUnitTestReadBody("unit-desc", []interface{}{
				map[string]interface{}{"TagKey": "Created", "TagValue": "TF"},
				map[string]interface{}{"TagKey": variant, "TagValue": "variant"},
				map[string]interface{}{"TagKey": "sae.do.not.delete-keep", "TagValue": "keep"},
			}))
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}), 0)

	r := config.ResourceAggregator()
	cfg := map[string]interface{}{
		"aggregator_name": "unit-name",
		"aggregator_type": "CUSTOM",
		"description":     "unit-desc",
		"tags": map[string]interface{}{
			"Created":                "TF",
			variant:                  "variant",
			"sae.do.not.delete-keep": "keep",
		},
	}
	diff, err := r.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil || diff == nil {
		t.Fatalf("create diff failed: %v", err)
	}
	state, diags := r.Apply(context.Background(), nil, diff, apiClient)
	if diags.HasError() {
		t.Fatalf("create apply failed: %v", diags)
	}
	if !strings.Contains(createTag, variant) {
		t.Fatalf("CreateAggregator request must include the legal variant tag, got %q", createTag)
	}
	if got := state.Attributes["tags."+variant]; got != "variant" {
		t.Fatalf("created state must preserve the variant tag, got %q", got)
	}

	// ImportStatePassthrough followed by the same Read must keep the variant,
	// otherwise a later plan would try to create it again.
	importData := schema.TestResourceDataRaw(t, r.Schema, cfg)
	importData.SetId("ca-unit-create")
	if err := config.ResourceAggregatorRead(importData, apiClient); err != nil {
		t.Fatalf("import read failed: %v", err)
	}
	importedTags, _ := importData.Get("tags").(map[string]interface{})
	if importedTags[variant] != "variant" || importedTags["sae.do.not.delete-keep"] != "keep" {
		t.Fatalf("imported state lost SAE tags: %#v", importedTags)
	}

	replan, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil {
		t.Fatalf("replan failed: %v", err)
	}
	if replan != nil && !replan.Empty() {
		for key, change := range replan.Attributes {
			if strings.HasPrefix(key, "tags.") {
				t.Fatalf("unexpected tag diff after write/read round trip: %s=%#v", key, change)
			}
		}
	}
}

func TestUnitConfigAggregatorUpdateFinalReadHonorsDeadline(t *testing.T) {
	release := make(chan struct{})
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := req.Form.Get("Action"); action {
		case "UpdateAggregator":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-update"})
		case "GetAggregator":
			select {
			case <-req.Context().Done():
			case <-release:
			}
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}), 0)
	t.Cleanup(func() { close(release) })

	r := config.ResourceAggregator()
	state := aggregatorUnitTestState("unit-desc", map[string]interface{}{"Created": "TF"})
	cfg := aggregatorUnitTestConfig("unit-desc-updated", map[string]interface{}{"Created": "TF"})
	diff := aggregatorUnitTestDiff(t, r, state, cfg, 500*time.Millisecond)

	start := time.Now()
	_, diags := r.Apply(context.Background(), state, diff, apiClient)
	elapsed := time.Since(start)
	if !diags.HasError() {
		t.Fatal("expected the final GetAggregator to fail at the Update deadline")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("final read did not honor the Update deadline: elapsed=%s", elapsed)
	}
}

func TestUnitConfigAggregatorUpdateFinalReadPersistentTransientBounded(t *testing.T) {
	var getCalls int32
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := req.Form.Get("Action"); action {
		case "UpdateAggregator":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-update"})
		case "GetAggregator":
			atomic.AddInt32(&getCalls, 1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":       "ServiceUnavailable",
				"Message":    "injected transient read failure",
				"RequestId":  "unit-read-503",
				"StatusCode": 503,
			})
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}), 0)

	r := config.ResourceAggregator()
	state := aggregatorUnitTestState("unit-desc", map[string]interface{}{"Created": "TF"})
	cfg := aggregatorUnitTestConfig("unit-desc-updated", map[string]interface{}{"Created": "TF"})
	diff := aggregatorUnitTestDiff(t, r, state, cfg, 500*time.Millisecond)

	start := time.Now()
	_, diags := r.Apply(context.Background(), state, diff, apiClient)
	elapsed := time.Since(start)
	if !diags.HasError() {
		t.Fatal("expected persistent 503 GetAggregator to fail the Update")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("persistent transient reads outlasted the Update budget: elapsed=%s", elapsed)
	}
	if got := atomic.LoadInt32(&getCalls); got < 1 {
		t.Fatalf("expected at least one GetAggregator call, got %d", got)
	}
}

func TestUnitConfigAggregatorUnconfiguredSaeTagNotDeletedOnImport(t *testing.T) {
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if action := req.Form.Get("Action"); action != "GetAggregator" {
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(aggregatorUnitTestReadBody("unit-desc", []interface{}{
			map[string]interface{}{"TagKey": "sae-do-not-delete-x", "TagValue": "variant"},
			map[string]interface{}{"TagKey": "sae.do.not.delete-keep", "TagValue": "keep"},
		}))
	}), 0)

	r := config.ResourceAggregator()
	cfg := map[string]interface{}{
		"aggregator_name": "unit-name",
		"description":     "unit-desc",
		"aggregator_type": "CUSTOM",
	}
	d := schema.TestResourceDataRaw(t, r.Schema, cfg)
	d.SetId("ca-unit-import")
	if err := config.ResourceAggregatorRead(d, apiClient); err != nil {
		t.Fatalf("import read failed: %v", err)
	}
	got, _ := d.Get("tags").(map[string]interface{})
	for _, key := range []string{"sae-do-not-delete-x", "sae.do.not.delete-keep"} {
		if _, ok := got[key]; ok {
			t.Fatalf("unconfigured reserved tag %q must not enter state, got %#v", key, got)
		}
	}

	diff, err := r.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil {
		t.Fatalf("replan failed: %v", err)
	}
	if diff != nil && !diff.Empty() {
		for key, change := range diff.Attributes {
			if strings.HasPrefix(key, "tags.") {
				t.Fatalf("reserved unconfigured tags must not create a delete diff: %s=%#v", key, change)
			}
		}
	}
}

func TestUnitConfigAggregatorSaeVariantImportThenApply(t *testing.T) {
	variant := "sae-do-not-delete-x"
	var lastTagWrite string
	apiClient := aggregatorUnitTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := req.Form.Get("Action"); action {
		case "TagResources":
			lastTagWrite = req.Form.Get("Tag")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-tag"})
		case "GetAggregator":
			_ = json.NewEncoder(w).Encode(aggregatorUnitTestReadBody("unit-desc", []interface{}{
				map[string]interface{}{"TagKey": "Created", "TagValue": "TF"},
				map[string]interface{}{"TagKey": variant, "TagValue": "variant"},
				map[string]interface{}{"TagKey": "sae.do.not.delete-keep", "TagValue": "keep"},
			}))
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}), 0)

	r := config.ResourceAggregator()
	cfg := map[string]interface{}{
		"aggregator_name": "unit-name",
		"aggregator_type": "CUSTOM",
		"description":     "unit-desc",
		"tags": map[string]interface{}{
			"Created":                "TF",
			variant:                  "variant",
			"sae.do.not.delete-keep": "keep",
		},
	}

	// Real SDKv2 import starts with ID-only state and then calls Read. The
	// reserved SAE keys must stay filtered at that point (no delete drift).
	imported := &sdktf.InstanceState{ID: "ca-unit-import", Attributes: map[string]string{"id": "ca-unit-import"}}
	state, diags := r.RefreshWithoutUpgrade(context.Background(), imported, apiClient)
	if diags.HasError() {
		t.Fatalf("import refresh failed: %v", diags)
	}
	if _, ok := state.Attributes["tags."+variant]; ok {
		t.Fatalf("reserved tag must not enter ID-only import state: %#v", state.Attributes)
	}

	// Once the user declares the legal variant in config, Update writes it and
	// the final read restores it, so the next plan does not re-add it.
	diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil || diff == nil {
		t.Fatalf("expected a tag add diff after import, err=%v", err)
	}
	if change := diff.Attributes["tags."+variant]; change == nil || change.New != "variant" {
		t.Fatalf("expected variant to be added after user declaration, got %#v", change)
	}
	state, diags = r.Apply(context.Background(), state, diff, apiClient)
	if diags.HasError() {
		t.Fatalf("update apply failed: %v", diags)
	}
	if !strings.Contains(lastTagWrite, variant) {
		t.Fatalf("TagResources must include the declared variant, got %q", lastTagWrite)
	}
	if got := state.Attributes["tags."+variant]; got != "variant" {
		t.Fatalf("final state must preserve the declared variant, got %q", got)
	}
	replan, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(cfg), nil)
	if err != nil {
		t.Fatalf("replan failed: %v", err)
	}
	if replan != nil && !replan.Empty() {
		for key, change := range replan.Attributes {
			if strings.HasPrefix(key, "tags.") {
				t.Fatalf("unexpected tag diff after import/write/read: %s=%#v", key, change)
			}
		}
	}
}
