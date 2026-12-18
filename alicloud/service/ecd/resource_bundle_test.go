package ecd_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecd"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_ecd_bundle",
		&resource.Sweeper{
			Name: "alicloud_ecd_bundle",
			F:    testSweepEcdBundle,
		})
}

func testSweepEcdBundle(region string) error {
	if sweep.SweepPreCheckWithRegions(region, true, config.EcdSupportRegions) {
		log.Printf("[INFO] Skipping Ecd Bundle unsupported region: %s", region)
		return nil
	}

	rawClient, err := ecdTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	aliyunClient := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "DescribeBundles"
	request := map[string]interface{}{}
	request["RegionId"] = aliyunClient.RegionId
	request["MaxResults"] = helper.PageSizeLarge
	request["BundleType"] = "CUSTOM"

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = aliyunClient.RpcPost("ecd", "2020-09-30", action, nil, request, true)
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

		resp, err := jsonpath.Get("$.Bundles", response)
		if err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.Bundles", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["BundleName"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Ecd Bundle: %s", item["BundleName"].(string))
				continue
			}
			action := "DeleteBundles"
			request := map[string]interface{}{
				"BundleId": []string{fmt.Sprint(item["BundleId"])},
				"RegionId": aliyunClient.RegionId,
			}
			_, err = aliyunClient.RpcPost("ecd", "2020-09-30", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Ecd Bundle (%s): %s", item["BundleName"].(string), err)
			}
			log.Printf("[INFO] Delete Ecd Bundle success: %s ", item["BundleName"].(string))
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudECDBundle_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecd_bundle.default"
	acctest.CheckoutSupportedRegions(t, true, config.EcdSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudECDBundleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecd.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcdBundle")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secdbundle%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudECDBundleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":           "${data.alicloud_ecd_images.default.ids.0}",
					"desktop_type":       "${data.alicloud_ecd_desktop_types.default.ids.0}",
					"root_disk_size_gib": "80",
					"user_disk_size_gib": []string{"70"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id":             acctest.CHECKSET,
						"desktop_type":         acctest.CHECKSET,
						"root_disk_size_gib":   "80",
						"user_disk_size_gib.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id": "${data.alicloud_ecd_images.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"language": "zh-HK",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"language": "zh-HK",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bundle_name": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bundle_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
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

func TestAccAliCloudECDBundle_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecd_bundle.default"
	acctest.CheckoutSupportedRegions(t, true, config.EcdSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudECDBundleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecd.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcdBundle")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secdbundle%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudECDBundleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                    "${data.alicloud_ecd_images.default.ids.0}",
					"desktop_type":                "${data.alicloud_ecd_desktop_types.default.ids.0}",
					"root_disk_size_gib":          "80",
					"user_disk_size_gib":          []string{"70"},
					"root_disk_performance_level": "PL1",
					"user_disk_performance_level": "PL1",
					"language":                    "zh-CN",
					"bundle_name":                 name,
					"description":                 name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id":                    acctest.CHECKSET,
						"desktop_type":                acctest.CHECKSET,
						"root_disk_size_gib":          "80",
						"user_disk_size_gib.#":        "1",
						"root_disk_performance_level": "PL1",
						"user_disk_performance_level": "PL1",
						"language":                    "zh-CN",
						"bundle_name":                 name,
						"description":                 name,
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

var AlicloudECDBundleMap0 = map[string]string{
	"user_disk_size_gib.#": acctest.CHECKSET,
}

func AlicloudECDBundleBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_ecd_images" "default" {
  		image_type            = "SYSTEM"
  		os_type               = "Windows"
  		desktop_instance_type = "eds.hf.4c8g"
	}

	data "alicloud_ecd_desktop_types" "default" {
  		instance_type_family = "eds.hf"
  		cpu_count            = 4
  		memory_size          = 8192
	}
`, name)
}

// lintignore: R001
func TestUnitAlicloudECDBundle(t *testing.T) {
	p := ecd.ResourceBundle()
	dInit, _ := schema.InternalMap(p.Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p.Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"description":                 "CreateEcdBundleValue",
		"desktop_type":                "CreateEcdBundleValue",
		"bundle_name":                 "CreateEcdBundleValue",
		"image_id":                    "CreateEcdBundleValue",
		"user_disk_size_gib":          []interface{}{70},
		"root_disk_size_gib":          80,
		"language":                    "CreateEcdBundleValue",
		"root_disk_performance_level": "CreateEcdBundleValue",
		"user_disk_performance_level": "CreateEcdBundleValue",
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
	rawClient, err := ecdTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetEcdBundle
		"Bundles": []interface{}{
			map[string]interface{}{
				"Description":             "CreateEcdBundleValue",
				"BundleName":              "CreateEcdBundleValue",
				"VolumeEncryptionEnabled": false,
				"ImageName":               "CreateEcdBundleValue",
				"DesktopTypeFamily":       "CreateEcdBundleValue",
				"BundleId":                "CreateEcdBundleValue",
				"BundleType":              "CreateEcdBundleValue",
				"OsType":                  "CreateEcdBundleValue",
				"DesktopType":             "CreateEcdBundleValue",
				"ProtocolType":            "CreateEcdBundleValue",
				"Disks": []interface{}{
					map[string]interface{}{
						"DiskType":             "SYSTEM",
						"DiskSize":             80,
						"DiskPerformanceLevel": "CreateEcdBundleValue",
					},
					map[string]interface{}{
						"DiskType":             "DATA",
						"DiskSize":             70,
						"DiskPerformanceLevel": "CreateEcdBundleValue",
					},
				},
				"ImageId": "CreateEcdBundleValue",
				"DesktopTypeAttribute": map[string]interface{}{
					"MemorySize": 4096,
					"CpuCount":   2,
					"GpuCount":   0,
				},
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateEcdBundle
		"BundleId": "CreateEcdBundleValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       ecdString(errorCode),
			Data:       ecdString(errorCode),
			Message:    ecdString(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecd_bundle", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			ecdMapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewGwsecdClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       ecdString("loadEndpoint error"),
			Data:       ecdString("loadEndpoint error"),
			Message:    ecdString("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = ecd.ResourceBundle().Create(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetEcdBundle Response
		"BundleId": "CreateEcdBundleValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateBundle" {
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
		err := ecd.ResourceBundle().Create(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p.Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	//Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewGwsecdClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       ecdString("loadEndpoint error"),
			Data:       ecdString("loadEndpoint error"),
			Message:    ecdString("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = ecd.ResourceBundle().Update(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"description": "UpdateEcdBundleValue",
		"bundle_name": "UpdateEcdBundleValue",
		"image_id":    "UpdateEcdBundleValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_ecd_bundle", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p.Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"Bundles": []interface{}{
			map[string]interface{}{
				"Description": "UpdateEcdBundleValue",
				"BundleName":  "UpdateEcdBundleValue",
				"ImageId":     "UpdateEcdBundleValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyBundle" {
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
		err := ecd.ResourceBundle().Update(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p.Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeBundles" {
				switch errorCode {
				case "{}":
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
		err := ecd.ResourceBundle().Read(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewGwsecdClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       ecdString("loadEndpoint error"),
			Data:       ecdString("loadEndpoint error"),
			Message:    ecdString("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = ecd.ResourceBundle().Delete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteBundles" {
				switch errorCode {
				case "NonRetryableError":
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
		err := ecd.ResourceBundle().Delete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}

}
