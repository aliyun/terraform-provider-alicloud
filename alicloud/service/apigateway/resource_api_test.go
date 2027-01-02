package apigateway_test

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/apigateway"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/cloudapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_api_gateway_api", &resource.Sweeper{
		Name: "alicloud_api_gateway_api",
		F:    testSweepApiGatewayApi,
	})
}

func testSweepApiGatewayApi(region string) error {
	if sweep.SweepPreCheckWithRegions(region, false, config.ApiGatewayNoSupportedRegions) {
		log.Printf("[INFO] Skipping API Gateway unsupported region: %s", region)
		return nil
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testacc",
		"tf_testacc",
	}

	req := cloudapi.CreateDescribeApisRequest()
	raw, err := client.WithCloudApiClient(func(cloudApiClient *cloudapi.Client) (interface{}, error) {
		return cloudApiClient.DescribeApis(req)
	})
	if err != nil {
		log.Printf("[ERROR] %s got an error %#v", req.GetActionName(), err)
		return nil
	}
	apis := raw.(*cloudapi.DescribeApisResponse)

	swept := false

	for _, v := range apis.ApiSummarys.ApiSummary {
		name := v.ApiName
		id := v.ApiId
		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				skip = false
				break
			}
		}
		if skip {
			log.Printf("[INFO] Skipping api: %s", name)
			continue
		}
		swept = true

		log.Printf("[INFO] Deleting Api: %s", name)

		req := cloudapi.CreateDeleteApiRequest()
		req.GroupId = v.GroupId
		req.ApiId = id

		_, err := client.WithCloudApiClient(func(cloudApiClient *cloudapi.Client) (interface{}, error) {
			return cloudApiClient.DeleteApi(req)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete Api (%s): %s", name, err)
		}
	}
	if swept {
		time.Sleep(5 * time.Second)
	}
	return nil
}

func TestAccAliCloudApigatewayApi_basic(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${alicloud_api_gateway_group.default.name}",
					"group_id":          "${alicloud_api_gateway_group.default.id}",
					"description":       "tf_testAcc_api description",
					"auth_type":         "APP",
					"force_nonce_check": "true",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                            name,
						"force_nonce_check":               "true",
						"http_service_config.0.address":   "http://apigateway-backend.alicloudapi.com:8080",
						"http_service_config.0.method":    "GET",
						"http_service_config.0.path":      "/web/cloudapi",
						"http_service_config.0.timeout":   "20",
						"http_service_config.0.aone_name": "cloudapi-openapi",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf_testAcc_api description_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf_testAcc_api description_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stage_names": []string{
						"RELEASE",
						"PRE",
						"TEST",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stage_names.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stage_names": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stage_names.#": "0",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"request_config": []map[string]string{{
			//			"protocol": "HTTP",
			//			"method":   "GET",
			//			"path":     "/test/path/test",
			//			"mode":     "MAPPING",
			//		}},
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"request_config.0.path": "/test/path/test",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi/update",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_service_config.0.path": "/web/cloudapi/update",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"service_type": "MOCK",
			//		"mock_service_config": []map[string]string{{
			//			"result":    "this is a mock test",
			//			"aone_name": "cloudapi-openapi",
			//		}},
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"service_type": "MOCK",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                       name,
						"service_type":               "HTTP",
						"description":                "tf_testAcc_api description",
						"request_config.0.path":      "/test/path",
						"http_service_config.0.path": "/web/cloudapi",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disable_internet": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disable_internet": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "false",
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

func TestAccAliCloudApigatewayApi_appCodeAuthType(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":               "${alicloud_api_gateway_group.default.name}",
					"group_id":           "${alicloud_api_gateway_group.default.id}",
					"description":        "tf_testAcc_api description",
					"auth_type":          "APP",
					"app_code_auth_type": "HEADER",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
					"disable_internet": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "HEADER",
						"disable_internet":   "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"app_code_auth_type": "HEADER_QUERY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "HEADER_QUERY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"app_code_auth_type": "DISABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "DISABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"app_code_auth_type": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "DISABLE",
					}),
				),
			},
			{
				// An explicit DEFAULT in the configuration must pass schema
				// validation and round-trip through ModifyApi/DescribeApi, so
				// that configurations generated from imported state (which
				// back-fill DEFAULT) stay applicable.
				Config: testAccConfig(map[string]interface{}{
					"app_code_auth_type": "DEFAULT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "DEFAULT",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Switching back from DEFAULT to an explicit value goes through
				// the same update path and must take effect.
				Config: testAccConfig(map[string]interface{}{
					"app_code_auth_type": "HEADER",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_code_auth_type": "HEADER",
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

func TestAccAliCloudApigatewayApi_disableInternet(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create with an explicit disable_internet: the create path
				// sends the configured value and the read path must round-trip
				// it back.
				Config: testAccConfig(map[string]interface{}{
					"name":             "${alicloud_api_gateway_group.default.name}",
					"group_id":         "${alicloud_api_gateway_group.default.id}",
					"description":      "tf_testAcc_api description",
					"auth_type":        "APP",
					"disable_internet": "true",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "true",
					}),
					testAccCheckApigatewayApiDisableInternet(resourceId, true),
				),
			},
			{
				// Removing disable_internet from the configuration reverts the
				// API to the service default: the parameter is not sent on the
				// update, and ModifyApi resets DisableInternet to false when
				// the parameter is absent.
				Config: testAccConfig(map[string]interface{}{
					"disable_internet": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "false",
					}),
					testAccCheckApigatewayApiDisableInternet(resourceId, false),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disable_internet": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disable_internet": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_internet": "false",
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

func TestAccAliCloudApigatewayApi_param(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	//testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	workingDir := t.TempDir()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		WorkingDir:        workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${alicloud_api_gateway_group.default.name}",
					"group_id":          "${alicloud_api_gateway_group.default.id}",
					"description":       "tf_testAcc_api description",
					"auth_type":         "APP",
					"force_nonce_check": "true",
					"request_config": []map[string]string{{
						"protocol":    "HTTP",
						"method":      "POST",
						"path":        "/test/path",
						"mode":        "MAPPING",
						"body_format": "FORM",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]string{{
						"name":          "request_param",
						"type":          "STRING",
						"required":      "OPTIONAL",
						"in":            "QUERY",
						"in_service":    "QUERY",
						"name_service":  "service_param",
						"description":   "request_desc",
						"default_value": "request_default",
					}},
					"constant_parameters": []map[string]string{{
						"name":        "constant_param",
						"value":       "constant_value",
						"in":          "HEAD",
						"description": "constant_desc",
					}},
					"system_parameters": []map[string]string{{
						"name":         "CaClientIp",
						"name_service": "clientIP",
						"in":           "HEAD",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "force_nonce_check", "true"),
					resource.TestCheckResourceAttr(resourceId, "request_config.0.method", "POST"),
					// request_parameters
					resource.TestCheckResourceAttr(resourceId, "request_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.name", "request_param"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.type", "STRING"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.required", "OPTIONAL"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.in", "QUERY"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.in_service", "QUERY"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.name_service", "service_param"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.description", "request_desc"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.default_value", "request_default"),
					// constant_parameters
					resource.TestCheckResourceAttr(resourceId, "constant_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.name", "constant_param"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.value", "constant_value"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.in", "HEAD"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.description", "constant_desc"),
					// system_parameters
					resource.TestCheckResourceAttr(resourceId, "system_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.name", "CaClientIp"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.name_service", "clientIP"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.in", "HEAD"),
					// read-only governance attributes
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters.*", map[string]string{
						"service_parameter_name": "service_param",
						"location":               "QUERY",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters_map.*", map[string]string{
						"request_parameter_name": "request_param",
						"service_parameter_name": "service_param",
					}),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),

			{
				Config: testAccConfig(map[string]interface{}{
					"request_parameters": []map[string]string{{
						"name":          "request_arg",
						"type":          "INT",
						"required":      "REQUIRED",
						"in":            "HEAD",
						"in_service":    "HEAD",
						"name_service":  "service_arg",
						"description":   "request_description",
						"default_value": "1",
					}},
					"constant_parameters": []map[string]string{{
						"name":        "constant_arg",
						"value":       "value",
						"in":          "QUERY",
						"description": "constant_description",
					}},
					"system_parameters": []map[string]string{{
						"name":         "CaDomain",
						"name_service": "domain",
						"in":           "QUERY",
						"demo_value":   "api.aliyun.com",
						"description":  "Request domain name",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					// request_parameters
					resource.TestCheckResourceAttr(resourceId, "request_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.name", "request_arg"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.type", "INT"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.required", "REQUIRED"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.in", "HEAD"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.in_service", "HEAD"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.name_service", "service_arg"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.description", "request_description"),
					checkRequestParametersAttr(resourceId, "request_parameters.0.default_value", "1"),
					// constant_parameters
					resource.TestCheckResourceAttr(resourceId, "constant_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.name", "constant_arg"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.value", "value"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.in", "QUERY"),
					checkRequestParametersAttr(resourceId, "constant_parameters.0.description", "constant_description"),
					// system_parameters
					resource.TestCheckResourceAttr(resourceId, "system_parameters.#", "1"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.name", "CaDomain"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.name_service", "domain"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.in", "QUERY"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.demo_value", "api.aliyun.com"),
					checkRequestParametersAttr(resourceId, "system_parameters.0.description", "Request domain name"),
				),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters.*", map[string]string{
						"service_parameter_name": "service_arg",
						"location":               "HEAD",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters_map.*", map[string]string{
						"request_parameter_name": "request_arg",
						"service_parameter_name": "service_arg",
					}),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
		},
	})
}

func TestAccAliCloudApigatewayApi_post(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${alicloud_api_gateway_group.default.name}",
					"group_id":          "${alicloud_api_gateway_group.default.id}",
					"description":       "tf_testAcc_api description",
					"auth_type":         "APP",
					"force_nonce_check": "true",
					"request_config": []map[string]string{{
						"protocol":    "HTTP",
						"method":      "POST",
						"path":        "/test/path",
						"mode":        "MAPPING",
						"body_format": "FORM",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":               "http://apigateway-backend.alicloudapi.com:8080",
						"method":                "POST",
						"path":                  "/web/cloudapi",
						"timeout":               "20",
						"aone_name":             "cloudapi-openapi",
						"content_type_category": "DEFAULT",
						"content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                        name,
						"force_nonce_check":                           "true",
						"request_config.0.protocol":                   "HTTP",
						"request_config.0.method":                     "POST",
						"request_config.0.path":                       "/test/path",
						"request_config.0.mode":                       "MAPPING",
						"request_config.0.body_format":                "FORM",
						"http_service_config.0.address":               "http://apigateway-backend.alicloudapi.com:8080",
						"http_service_config.0.method":                "POST",
						"http_service_config.0.path":                  "/web/cloudapi",
						"http_service_config.0.timeout":               "20",
						"http_service_config.0.aone_name":             "cloudapi-openapi",
						"http_service_config.0.content_type_category": "DEFAULT",
						"http_service_config.0.content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_service_config": []map[string]string{{
						"address":               "https://www.aliyun.com",
						"method":                "PUT",
						"path":                  "/web/cloudapi/update",
						"timeout":               "30",
						"aone_name":             "cloudapi-task",
						"content_type_category": "CUSTOM",
						"content_type_value":    "application/json",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_service_config.0.address":               "https://www.aliyun.com",
						"http_service_config.0.method":                "PUT",
						"http_service_config.0.path":                  "/web/cloudapi/update",
						"http_service_config.0.timeout":               "30",
						"http_service_config.0.aone_name":             "cloudapi-task",
						"http_service_config.0.content_type_category": "CUSTOM",
						"http_service_config.0.content_type_value":    "application/json",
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

func TestAccAliCloudApigatewayApi_convertBackend(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence_vpc)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${alicloud_api_gateway_group.default.name}" + "_http",
					"group_id":          "${alicloud_api_gateway_group.default.id}",
					"description":       "tf_testAcc_api http",
					"auth_type":         "APP",
					"force_nonce_check": "true",
					"request_config": []map[string]string{{
						"protocol":    "HTTP",
						"method":      "POST",
						"path":        "/test/path",
						"mode":        "MAPPING",
						"body_format": "FORM",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "POST",
						"path":      "/web/cloudapi",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                            name + "_http",
						"description":                     "tf_testAcc_api http",
						"force_nonce_check":               "true",
						"request_config.0.protocol":       "HTTP",
						"request_config.0.method":         "POST",
						"request_config.0.path":           "/test/path",
						"request_config.0.mode":           "MAPPING",
						"request_config.0.body_format":    "FORM",
						"http_service_config.0.address":   "http://apigateway-backend.alicloudapi.com:8080",
						"http_service_config.0.method":    "POST",
						"http_service_config.0.path":      "/web/cloudapi",
						"http_service_config.0.timeout":   "20",
						"http_service_config.0.aone_name": "cloudapi-openapi",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${alicloud_api_gateway_group.default.name}" + "_vpc",
					"group_id":          "${alicloud_api_gateway_group.default.id}",
					"description":       "tf_testAcc_api vpc",
					"auth_type":         "ANONYMOUS",
					"force_nonce_check": "false",
					"request_config": []map[string]string{{
						"protocol":    "HTTPS",
						"method":      "PUT",
						"path":        "/test/path/vpc",
						"mode":        "MAPPING_PASSTHROUGH",
						"body_format": "STREAM",
					}},
					"service_type": "HTTP-VPC",
					"http_vpc_service_config": []map[string]string{{
						"name":      "${alicloud_api_gateway_vpc_access.default.name}",
						"method":    "POST",
						"path":      "/web/cloudapi/vpc",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                name + "_vpc",
						"description":                         "tf_testAcc_api vpc",
						"auth_type":                           "ANONYMOUS",
						"force_nonce_check":                   "false",
						"request_config.0.protocol":           "HTTPS",
						"request_config.0.method":             "PUT",
						"request_config.0.path":               "/test/path/vpc",
						"request_config.0.mode":               "MAPPING_PASSTHROUGH",
						"request_config.0.body_format":        "STREAM",
						"http_vpc_service_config.0.name":      name,
						"http_vpc_service_config.0.method":    "POST",
						"http_vpc_service_config.0.path":      "/web/cloudapi/vpc",
						"http_vpc_service_config.0.timeout":   "20",
						"http_vpc_service_config.0.aone_name": "cloudapi-openapi",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_vpc(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence_vpc)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/vpc",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP-VPC",
					"http_vpc_service_config": []map[string]string{{
						"name":                  "${alicloud_api_gateway_vpc_access.default.name}",
						"method":                "GET",
						"path":                  "/web/cloudapi/vpc",
						"timeout":               "20",
						"aone_name":             "cloudapi-openapi",
						"vpc_scheme":            "https",
						"content_type_category": "DEFAULT",
						"content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                 name,
						"http_vpc_service_config.0.name":       name,
						"http_vpc_service_config.0.method":     "GET",
						"http_vpc_service_config.0.path":       "/web/cloudapi/vpc",
						"http_vpc_service_config.0.timeout":    "20",
						"http_vpc_service_config.0.aone_name":  "cloudapi-openapi",
						"http_vpc_service_config.0.vpc_scheme": "https",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "http_vpc_service_config.0.vpc_id", "alicloud_vpc.default", "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_vpc_service_config": []map[string]string{{
						"name":                  "${alicloud_api_gateway_vpc_access.update.name}",
						"method":                "HEAD",
						"path":                  "/web/cloudapi/vpc/update",
						"timeout":               "30",
						"aone_name":             "cloudapi-task",
						"vpc_scheme":            "http",
						"content_type_category": "CUSTOM",
						"content_type_value":    "application/json",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_vpc_service_config.0.name":                  name + "_update",
						"http_vpc_service_config.0.method":                "HEAD",
						"http_vpc_service_config.0.path":                  "/web/cloudapi/vpc/update",
						"http_vpc_service_config.0.timeout":               "30",
						"http_vpc_service_config.0.aone_name":             "cloudapi-task",
						"http_vpc_service_config.0.vpc_scheme":            "http",
						"http_vpc_service_config.0.content_type_category": "CUSTOM",
						"http_vpc_service_config.0.content_type_value":    "application/json",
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

func TestAccAliCloudApigatewayApi_fc(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.FcNoSupportedRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/vpc",
						"mode":     "MAPPING",
					}},
					"service_type": "FunctionCompute",
					"fc_service_config": []map[string]string{{
						"function_version":      "2.0",
						"function_type":         "FCEvent",
						"qualifier":             "LATEST",
						"region":                acctest.DefaultRegionToTest,
						"function_name":         name + "Func",
						"service_name":          name,
						"timeout":               "20",
						"arn_role":              "cloudapi-openapi",
						"content_type_category": "DEFAULT",
						"content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "2.0",
						"fc_service_config.0.function_type":         "FCEvent",
						"fc_service_config.0.qualifier":             "LATEST",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.function_name":         name + "Func",
						"fc_service_config.0.service_name":          name,
						"fc_service_config.0.timeout":               "20",
						"fc_service_config.0.arn_role":              "cloudapi-openapi",
						"fc_service_config.0.content_type_category": "DEFAULT",
						"fc_service_config.0.content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fc_service_config": []map[string]string{{
						"function_version":      "2.0",
						"function_type":         "FCEvent",
						"qualifier":             "1.0",
						"region":                "ap-southeast-1",
						"function_name":         name + "_update",
						"service_name":          name + "_update",
						"timeout":               "30",
						"arn_role":              "cloudapi-task",
						"content_type_category": "CUSTOM",
						"content_type_value":    "application/json",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "2.0",
						"fc_service_config.0.function_type":         "FCEvent",
						"fc_service_config.0.qualifier":             "1.0",
						"fc_service_config.0.region":                "ap-southeast-1",
						"fc_service_config.0.function_name":         name + "_update",
						"fc_service_config.0.service_name":          name + "_update",
						"fc_service_config.0.timeout":               "30",
						"fc_service_config.0.arn_role":              "cloudapi-task",
						"fc_service_config.0.content_type_category": "CUSTOM",
						"fc_service_config.0.content_type_value":    "application/json",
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

func TestAccAliCloudApigatewayApi_fc2(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.FcNoSupportedRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/fc",
						"mode":     "MAPPING",
					}},
					"service_type": "FunctionCompute",
					"fc_service_config": []map[string]string{{
						"function_version":      "2.0",
						"function_type":         "HttpTrigger",
						"function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"path":                  "/test/path/fc",
						"method":                "GET",
						"only_business_path":    "false",
						"region":                acctest.DefaultRegionToTest,
						"timeout":               "20",
						"arn_role":              "cloudapi-openapi",
						"content_type_category": "DEFAULT",
						"content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "2.0",
						"fc_service_config.0.function_type":         "HttpTrigger",
						"fc_service_config.0.function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":                  "/test/path/fc",
						"fc_service_config.0.method":                "GET",
						"fc_service_config.0.only_business_path":    "false",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":               "20",
						"fc_service_config.0.arn_role":              "cloudapi-openapi",
						"fc_service_config.0.content_type_category": "DEFAULT",
						"fc_service_config.0.content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fc_service_config": []map[string]string{{
						"function_version":      "3.0",
						"function_type":         "HttpTrigger",
						"function_base_url":     "http://apigateway-update.alicloudapi.com/fcapp.run/",
						"path":                  "/test/path/fc/update",
						"method":                "POST",
						"only_business_path":    "true",
						"region":                acctest.DefaultRegionToTest,
						"timeout":               "30",
						"arn_role":              "cloudapi-task",
						"content_type_category": "CUSTOM",
						"content_type_value":    "application/json",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "3.0",
						"fc_service_config.0.function_type":         "HttpTrigger",
						"fc_service_config.0.function_base_url":     "http://apigateway-update.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":                  "/test/path/fc/update",
						"fc_service_config.0.method":                "POST",
						"fc_service_config.0.only_business_path":    "true",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":               "30",
						"fc_service_config.0.arn_role":              "cloudapi-task",
						"fc_service_config.0.content_type_category": "CUSTOM",
						"fc_service_config.0.content_type_value":    "application/json",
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

func TestAccAliCloudApigatewayApi_fc3(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.FcNoSupportedRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/fc3",
						"mode":     "MAPPING",
					}},
					"service_type": "FunctionCompute",
					"fc_service_config": []map[string]string{{
						"function_version":      "3.0",
						"function_type":         "HttpTrigger",
						"function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"path":                  "/test/path/fc3",
						"method":                "GET",
						"only_business_path":    "false",
						"region":                acctest.DefaultRegionToTest,
						"timeout":               "20",
						"arn_role":              "cloudapi-openapi",
						"content_type_category": "CLIENT",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "3.0",
						"fc_service_config.0.function_type":         "HttpTrigger",
						"fc_service_config.0.function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":                  "/test/path/fc3",
						"fc_service_config.0.method":                "GET",
						"fc_service_config.0.only_business_path":    "false",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":               "20",
						"fc_service_config.0.arn_role":              "cloudapi-openapi",
						"fc_service_config.0.content_type_category": "CLIENT",
						"fc_service_config.0.content_type_value":    "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fc_service_config": []map[string]string{{
						"function_version":      "3.0",
						"function_type":         "HttpTrigger",
						"function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"path":                  "/test/path/update",
						"method":                "GET",
						"only_business_path":    "false",
						"region":                acctest.DefaultRegionToTest,
						"timeout":               "20",
						"arn_role":              "cloudapi-openapi",
						"content_type_category": "DEFAULT",
						"content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "3.0",
						"fc_service_config.0.function_type":         "HttpTrigger",
						"fc_service_config.0.function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":                  "/test/path/update",
						"fc_service_config.0.method":                "GET",
						"fc_service_config.0.only_business_path":    "false",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":               "20",
						"fc_service_config.0.arn_role":              "cloudapi-openapi",
						"fc_service_config.0.content_type_category": "DEFAULT",
						"fc_service_config.0.content_type_value":    "application/x-www-form-urlencoded; charset=UTF-8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fc_service_config": []map[string]string{{
						"function_version":      "3.0",
						"function_type":         "HttpTrigger",
						"function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"path":                  "/test/path/fc3",
						"method":                "GET",
						"only_business_path":    "false",
						"region":                acctest.DefaultRegionToTest,
						"timeout":               "20",
						"arn_role":              "cloudapi-openapi",
						"content_type_category": "CUSTOM",
						"content_type_value":    "application/json",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                      name,
						"fc_service_config.0.function_version":      "3.0",
						"fc_service_config.0.function_type":         "HttpTrigger",
						"fc_service_config.0.function_base_url":     "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":                  "/test/path/fc3",
						"fc_service_config.0.method":                "GET",
						"fc_service_config.0.only_business_path":    "false",
						"fc_service_config.0.region":                acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":               "20",
						"fc_service_config.0.arn_role":              "cloudapi-openapi",
						"fc_service_config.0.content_type_category": "CUSTOM",
						"fc_service_config.0.content_type_value":    "application/json",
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

func TestAccAliCloudApigatewayApi_convertFc(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.FcNoSupportedRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{

			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/vpc",
						"mode":     "MAPPING",
					}},
					"service_type": "FunctionCompute",
					"fc_service_config": []map[string]string{{
						"function_version": "2.0",
						"function_type":    "FCEvent",
						"qualifier":        "LATEST",
						"region":           acctest.DefaultRegionToTest,
						"function_name":    name + "Func",
						"service_name":     name,
						"timeout":          "20",
						"arn_role":         "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                 name,
						"fc_service_config.0.function_version": "2.0",
						"fc_service_config.0.function_type":    "FCEvent",
						"fc_service_config.0.qualifier":        "LATEST",
						"fc_service_config.0.region":           acctest.DefaultRegionToTest,
						"fc_service_config.0.function_name":    name + "Func",
						"fc_service_config.0.service_name":     name,
						"fc_service_config.0.timeout":          "20",
						"fc_service_config.0.arn_role":         "cloudapi-openapi",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fc_service_config": []map[string]string{{
						"function_version":   "2.0",
						"function_type":      "HttpTrigger",
						"function_base_url":  "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"path":               "/test/path/fc",
						"method":             "GET",
						"only_business_path": "false",
						"region":             acctest.DefaultRegionToTest,
						"timeout":            "20",
						"arn_role":           "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                                   name,
						"fc_service_config.0.function_version":   "2.0",
						"fc_service_config.0.service_name":       "",
						"fc_service_config.0.function_name":      "",
						"fc_service_config.0.qualifier":          "",
						"fc_service_config.0.function_type":      "HttpTrigger",
						"fc_service_config.0.function_base_url":  "http://apigateway-backend.alicloudapi.com/fcapp.run/",
						"fc_service_config.0.path":               "/test/path/fc",
						"fc_service_config.0.method":             "GET",
						"fc_service_config.0.only_business_path": "false",
						"fc_service_config.0.region":             acctest.DefaultRegionToTest,
						"fc_service_config.0.timeout":            "20",
						"fc_service_config.0.arn_role":           "cloudapi-openapi",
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

func TestAccAliCloudApigatewayApi_multi(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default.9"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}" + "${count.index}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/${count.index}",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi/${count.index}",
						"timeout":   "20",
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]string{{
						"name":         "testparam",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "testparams",
					}},
					"count": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_mock(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.FcNoSupportedRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api mock",
					"auth_type":   "APP",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path/fc",
						"mode":     "MAPPING",
					}},
					"service_type": "MOCK",
					"mock_service_config": []map[string]string{{
						"result":    "success",
						"aone_name": "cloudapi-openapi",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                            name,
						"description":                     "tf_testAcc_api mock",
						"mock_service_config.0.result":    "success",
						"mock_service_config.0.aone_name": "cloudapi-openapi",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mock_service_config": []map[string]string{{
						"result":    "OK",
						"aone_name": "cloudapi-task",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                            name,
						"mock_service_config.0.result":    "OK",
						"mock_service_config.0.aone_name": "cloudapi-task",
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

func TestAccAliCloudApigatewayApi_governance(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiGovernance_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	workingDir := t.TempDir()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		WorkingDir:   workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                   "${alicloud_api_gateway_group.default.name}",
					"group_id":               "${alicloud_api_gateway_group.default.id}",
					"description":            "tf_testAcc_api governance description",
					"auth_type":              "APP",
					"stage_names":            []string{"RELEASE"},
					"visibility":             "PRIVATE",
					"allow_signature_method": "HmacSHA256",
					"result_type":            "JSON",
					"result_sample":          "Result sample v1",
					"fail_result_sample":     "Fail result sample v1",
					"disable_internet":       false,
					"error_code_samples": []map[string]interface{}{
						{
							"code":    "400",
							"message": "Invalid-parameter v1",
						},
						// The plain "-" concatenation of this identity equals
						// the sample above ("400-Invalid-parameter v1"), so a
						// hash built on the concatenation alone would silently
						// drop one of the two distinct samples.
						{
							"code":    "400-Invalid",
							"message": "parameter v1",
						},
					},
					"request_config": []map[string]interface{}{{
						"protocol":              "HTTP",
						"method":                "GET",
						"path":                  "/test/path",
						"mode":                  "MAPPING",
						"post_body_description": "post body description v1",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]interface{}{
						{
							"name":         "age",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "age",
							"demo_value":   "20",
							"enum_value":   "10,20,30",
							// 0 is a valid lower bound: the write side only
							// sends boundaries the raw configuration sets
							// explicitly, so a configured 0 must reach the
							// API and round-trip instead of being dropped
							// by the zero-value short-circuit.
							"min_value": 0,
							"max_value": 100,
						},
						{
							"name":         "nick",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "nick",
							"max_length":   32,
						},
					},
					// The API Gateway replaces the description of a predefined
					// system parameter with its own built-in value (CaClientIp
					// comes back as "ClientIP"), so the test configures the
					// built-in value to keep the round trip stable. The
					// gateway also auto-fills the demo value of CaClientIp
					// with this default at creation and silently drops later
					// value changes in ModifyApi, so the test keeps the value
					// stable and the modification coverage is offset in the
					// import step below.
					"system_parameters": []map[string]interface{}{
						{
							"name":         "CaClientIp",
							"name_service": "clientIp",
							"in":           "HEAD",
							"demo_value":   "192.168.1.1",
							"description":  "ClientIP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                            "tf_testAcc_api governance description",
						"visibility":                             "PRIVATE",
						"allow_signature_method":                 "HmacSHA256",
						"result_type":                            "JSON",
						"result_sample":                          "Result sample v1",
						"fail_result_sample":                     "Fail result sample v1",
						"web_socket_api_type":                    "COMMON",
						"disable_internet":                       "false",
						"error_code_samples.#":                   "2",
						"request_config.0.post_body_description": "post body description v1",
						"request_parameters.#":                   "2",
						"system_parameters.#":                    "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"code":    "400",
						"message": "Invalid-parameter v1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"code":    "400-Invalid",
						"message": "parameter v1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
						"name":       "age",
						"demo_value": "20",
						"enum_value": "10,20,30",
						"min_value":  "0",
						"max_value":  "100",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
						"name":       "nick",
						"max_length": "32",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "system_parameters.*", map[string]string{
						"name":        "CaClientIp",
						"demo_value":  "192.168.1.1",
						"description": "ClientIP",
					}),
					resource.TestCheckResourceAttr(resourceId, "deployed_infos.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "deployed_infos.*", map[string]string{
						"stage_name": "RELEASE",
					}),
					resource.TestCheckResourceAttr(resourceId, "service_parameters.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters.*", map[string]string{
						"service_parameter_name": "age",
						"location":               "QUERY",
						"parameter_type":         "INT",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters.*", map[string]string{
						"service_parameter_name": "nick",
						"location":               "QUERY",
						"parameter_type":         "STRING",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "service_parameters_map.*", map[string]string{
						"request_parameter_name": "age",
						"service_parameter_name": "age",
					}),
					resource.TestCheckResourceAttr(resourceId, "result_descriptions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "result_body_model", ""),
					resource.TestCheckResourceAttr(resourceId, "backend_name", ""),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, []string{"request_config.0.post_body_description"}),
			{
				// open_id_connect_config requires auth_type APPOPENID at plan
				// time; the gateway rejects arbitrary key material at apply, so
				// only the plan-time guard is exercised here. Real applies with
				// a public key are covered by the openIdConnectConfig test.
				Config: testAccConfig(map[string]interface{}{
					"auth_type": "APPOPENID",
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-public-key-id",
						"public_key":          "tf-test-public-key",
					}},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"open_id_connect_config": acctest.REMOVEKEY,
					// The map carries the plan-only step's APPOPENID forward,
					// and the gateway requires an OpenIdConnectConfig for an
					// APPOPENID modify, so the block removal restores APP.
					"auth_type":              "APP",
					"visibility":             "PUBLIC",
					"allow_signature_method": "HmacSHA1,HmacSHA256",
					"result_type":            "TEXT",
					"result_sample":          "Result sample v2",
					"fail_result_sample":     "Fail result sample v2",
					// Non-COMMON WebSocketApiType values apply to WS/WSS
					// bidirectional APIs; the gateway rejects them on an
					// HTTP-protocol API with WebSocketUnsupported, so the
					// update coverage keeps COMMON.
					"web_socket_api_type": "COMMON",
					"disable_internet":    true,
					"error_code_samples": []map[string]interface{}{
						{
							"code":    "500",
							"message": "Internal error v2",
						},
					},
					"request_config": []map[string]interface{}{{
						"protocol":              "HTTP",
						"method":                "GET",
						"path":                  "/test/path",
						"mode":                  "MAPPING",
						"post_body_description": "post body description v2",
					}},
					"request_parameters": []map[string]interface{}{
						{
							"name":         "age",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "age",
							"demo_value":   "30",
							"enum_value":   "30,40,50",
							"min_value":    2,
							"max_value":    200,
						},
						{
							"name":         "nick",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "nick",
							"max_length":   64,
						},
					},
					"system_parameters": []map[string]interface{}{
						{
							"name":         "CaClientIp",
							"name_service": "clientIp",
							"in":           "HEAD",
							"demo_value":   "192.168.1.1",
							"description":  "ClientIP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"visibility":                             "PUBLIC",
						"allow_signature_method":                 "HmacSHA1,HmacSHA256",
						"result_type":                            "TEXT",
						"result_sample":                          "Result sample v2",
						"fail_result_sample":                     "Fail result sample v2",
						"web_socket_api_type":                    "COMMON",
						"disable_internet":                       "true",
						"error_code_samples.#":                   "1",
						"request_config.0.post_body_description": "post body description v2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"code":    "500",
						"message": "Internal error v2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
						"name":       "age",
						"demo_value": "30",
						"enum_value": "30,40,50",
						"min_value":  "2",
						"max_value":  "200",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
						"name":       "nick",
						"max_length": "64",
					}),
					// The demo value and description stay at the stored
					// values: the gateway drops later demo_value changes in
					// ModifyApi, so a declared different value would produce
					// a permanent difference.
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "system_parameters.*", map[string]string{
						"name":        "CaClientIp",
						"demo_value":  "192.168.1.1",
						"description": "ClientIP",
					}),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, []string{"request_config.0.post_body_description"}),
			{
				// Removing error_code_samples stops managing the remote
				// samples: the difference against the stored sample is
				// suppressed and the update resends the stored set, so the
				// remote keeps the sample instead of being cleared. Emptying
				// result_sample and fail_result_sample and flipping
				// disable_internet back to false must still clear those remote
				// settings, and the disable_internet step covers the true→false
				// direction.
				Config: testAccConfig(map[string]interface{}{
					"open_id_connect_config": acctest.REMOVEKEY,
					"visibility":             "PUBLIC",
					"allow_signature_method": "HmacSHA1,HmacSHA256",
					"result_type":            "TEXT",
					"result_sample":          "",
					"fail_result_sample":     "",
					"web_socket_api_type":    "COMMON",
					"disable_internet":       false,
					"error_code_samples":     acctest.REMOVEKEY,
					"request_config": []map[string]interface{}{{
						"protocol":              "HTTP",
						"method":                "GET",
						"path":                  "/test/path",
						"mode":                  "MAPPING",
						"post_body_description": "post body description v2",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]interface{}{
						{
							"name":         "age",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "age",
							"demo_value":   "30",
							"enum_value":   "30,40,50",
							// Back to 0: the update must tighten the bound to 0
							// (not silently keep 2); the refresh-backed check
							// below proves the 0 round-trips through DescribeApi.
							"min_value": 0,
							"max_value": 200,
						},
						{
							"name":         "nick",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "nick",
							"max_length":   64,
						},
					},
					"system_parameters": []map[string]interface{}{
						{
							"name":         "CaClientIp",
							"name_service": "clientIp",
							"in":           "HEAD",
							"demo_value":   "192.168.1.1",
							"description":  "ClientIP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"visibility":             "PUBLIC",
						"allow_signature_method": "HmacSHA1,HmacSHA256",
						"result_type":            "TEXT",
						"result_sample":          "",
						"fail_result_sample":     "",
						"web_socket_api_type":    "COMMON",
						"disable_internet":       "false",
						"error_code_samples.#":   "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"code":    "500",
						"message": "Internal error v2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
						"name":      "age",
						"min_value": "0",
					}),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, []string{"request_config.0.post_body_description"}),
		},
	})
}

// A throwaway RSA public key in PEM format: the gateway only needs a
// syntactically valid key to persist the OpenID Connect settings, so the
// test does not depend on any key registered outside Terraform.
const testApigatewayApiOpenIdPublicKey = "-----BEGIN PUBLIC KEY-----\\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAsWkiMWB17jkGYOoYtGr5\\nyl2J9EpDm/QMkz7h4pEXYX35Qwtdm7BJA4HCsjjzM2KXkjO1ElKEL1N8LhIpAIGL\\nh8ReEkntoTfr/rbUGqx4qPXIXzWHks3PUtb8eB8hey/Y6TJe1J7M45z4E9CLUEW7\\n/S+P2SCNZb6vuab6GrbZ5hjI3onHDsZX3jrqGuAfpiZAer4gBdZQcpT2JQKr6ULz\\nz7EgzAAMBWSYYSZguu2U49VZUJhIk7ssfnF5A5jIrwwt+Dpd8MX98NCOljDoLvMv\\n2byxqeIe3/MmPWe6vqCRFD7AKQmP++UCTLIkkSCe7cS6jp1BwmcyB07KAK7HlTxZ\\nIQIDAQAB\\n-----END PUBLIC KEY-----"

const testApigatewayApiOpenIdPublicKeyUpdated = "-----BEGIN PUBLIC KEY-----\\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA6BPz+vPlJJQxCC/irZOH\\ndkZQFZL7IWO+oOZk18KdERRuvIe+Y9NLddSb3YdOG7mFiXhEmrkDSK2rChjhh44m\\nHIy6ann5x4HTCSyEOLJBq2di6u4MzUJrOGYurSa2t18mZZXXqTVybb0V7KPQByAw\\neJWh7hfC9eNb+PKH3iMdztGqjNgH1mkfQmi03hMBKdDHKrplByTy3Y4/s/ysy/L0\\ne6hmFkIOskZcV2ZWS74qYdJ1sdVmzmoj0M5M6bukAGP34FRgHZWUZhfM9cCN4nbw\\nNHc2S5fcKMtlybeN9TCA4RyW7q6oKO05u1LNE7YNoQvavxx2VQUYnDDkpMFJIn7q\\nfQIDAQAB\\n-----END PUBLIC KEY-----"

func TestAccAliCloudApigatewayApi_openIdConnectConfig(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiOpenId_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)
	decodedKey := strings.ReplaceAll(testApigatewayApiOpenIdPublicKey, "\\n", "\n")
	decodedKeyUpdated := strings.ReplaceAll(testApigatewayApiOpenIdPublicKeyUpdated, "\\n", "\n")

	workingDir := t.TempDir()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		WorkingDir:   workingDir,
		Steps: []resource.TestStep{
			{
				// A public key that is unknown at plan time (referencing the
				// computed id of a resource created in the same plan) must not
				// be treated as an empty or missing value.
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APPOPENID",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          "${alicloud_api_gateway_group.default.id}",
					}},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// A real apply: the OpenID Connect settings reach the API and
				// DescribeApi echoes the persisted key id and public key.
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APPOPENID",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          testApigatewayApiOpenIdPublicKey,
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auth_type": "APPOPENID"}),
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          decodedKey,
					}),
					testAccCheckApigatewayApiOpenIdFieldValue(resourceId, "public_key_id", "tf-test-open-id-key"),
					testAccCheckApigatewayApiOpenIdFieldValue(resourceId, "public_key", decodedKey),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// The block is mutable in place: rotate the key material and
				// the token parameter name and confirm the new identity
				// reaches the API and comes back through DescribeApi.
				Config: testAccConfig(map[string]interface{}{
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token_rotated",
						"public_key_id":       "tf-test-open-id-key-rotated",
						"public_key":          testApigatewayApiOpenIdPublicKeyUpdated,
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token_rotated",
						"public_key_id":       "tf-test-open-id-key-rotated",
						"public_key":          decodedKeyUpdated,
					}),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.public_key_id", "tf-test-open-id-key-rotated"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.public_key", decodedKeyUpdated),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.id_token_param_name", "id_token_rotated"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// Switching the mode to BUSINESS requires the token parameter
				// to exist among the API request parameters. In BUSINESS mode
				// the gateway drops PublicKey/PublicKeyId, so the state must
				// follow the returned settings instead of retaining stale key
				// material.
				Config: testAccConfig(map[string]interface{}{
					"request_parameters": []map[string]interface{}{{
						"name":         "id_token_rotated",
						"type":         "STRING",
						"required":     "OPTIONAL",
						"in":           "QUERY",
						"in_service":   "QUERY",
						"name_service": "id_token_rotated",
					}},
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "BUSINESS",
						"id_token_param_name": "id_token_rotated",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
						"open_id_api_type":    "BUSINESS",
						"id_token_param_name": "id_token_rotated",
					}),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.open_id_api_type", "BUSINESS"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.id_token_param_name", "id_token_rotated"),
					testAccCheckApigatewayApiOpenIdFieldValue(resourceId, "public_key_id", ""),
					testAccCheckApigatewayApiOpenIdFieldValue(resourceId, "public_key", ""),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// The block is Optional+Computed, so a configuration that omits
				// it keeps the last applied settings instead of failing the
				// update: an unrelated change under APPOPENID auth resends the
				// state block (an APPOPENID ModifyApi requires
				// OpenIdConnectConfig), and the remote configuration stays put.
				Config: testAccConfig(map[string]interface{}{
					"description":            "tf_testAcc_api description updated",
					"open_id_connect_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
						"open_id_api_type":    "BUSINESS",
						"id_token_param_name": "id_token_rotated",
					}),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.open_id_api_type", "BUSINESS"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.id_token_param_name", "id_token_rotated"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// An unrelated update after import keeps the imported block in
				// the remote configuration without clearing it or introducing
				// a permanent plan difference.
				Config: testAccConfig(map[string]interface{}{
					"description":            "tf_testAcc_api description updated twice",
					"open_id_connect_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
						"open_id_api_type":    "BUSINESS",
						"id_token_param_name": "id_token_rotated",
					}),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.open_id_api_type", "BUSINESS"),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.0.id_token_param_name", "id_token_rotated"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// Switching an existing APPOPENID API back to APP while
				// removing the block must not treat the state-backfilled
				// block as user input at plan time, and the update must omit
				// the stale block for the non-APPOPENID auth type.
				Config: testAccConfig(map[string]interface{}{
					"auth_type":              "APP",
					"open_id_connect_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auth_type": "APP", "description": "tf_testAcc_api description updated twice"}),
					testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, nil),
					resource.TestCheckResourceAttr(resourceId, "open_id_connect_config.#", "0"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// The computed backfill keeps the plan clean: a configuration
				// that omits the block shows no permanent difference.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_openIdConnectConfigAuthTypeMismatch(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiOpenIdAuth_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The gateway accepts the create under APP auth but silently
				// drops the block, which drifts forever; the provider must
				// reject the combination at plan time instead. The step fails
				// in CustomizeDiff before any cloud resource is created.
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          testApigatewayApiOpenIdPublicKey,
					}},
				}),
				ExpectError: regexp.MustCompile(`open_id_connect_config can only be declared when auth_type is APPOPENID, got "APP"`),
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_systemParameters(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiSystemParam_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)
	apiResourceId := ""
	verifyRejectedUpdate := func() {
		if apiResourceId == "" {
			t.Fatal("api resource id was not captured from the created state")
		}
		if err := testAccVerifyApigatewayApiSystemParameterRemote(apiResourceId, "CaClientIp", "192.168.1.1", "ClientIP"); err != nil {
			t.Fatalf("rejected update wrote partial state: %s", err)
		}
	}
	buildConfig := func(systemParametersBody, extraConfig string) string {
		return fmt.Sprintf(`
%s

%s

resource "alicloud_api_gateway_api" "default" {
  name        = alicloud_api_gateway_group.default.name
  group_id    = alicloud_api_gateway_group.default.id
  description = "tf_testAcc_api system parameters"
  auth_type   = "APP"

  request_config {
    protocol = "HTTP"
    method   = "GET"
    path     = "/test/path"
    mode     = "MAPPING"
  }

  service_type = "HTTP"

  http_service_config {
    address   = "http://apigateway-backend.alicloudapi.com:8080"
    method    = "GET"
    path      = "/web/cloudapi"
    timeout   = 20
    aone_name = "cloudapi-openapi"
  }

  %s
}
`, resourceApigatewayApiConfigDependence(name), extraConfig, systemParametersBody)
	}
	storedDefaultsCheck := resource.ComposeTestCheckFunc(
		resource.TestCheckTypeSetElemNestedAttrs(resourceId, "system_parameters.*", map[string]string{
			"name":         "CaClientIp",
			"name_service": "clientIp",
			"in":           "HEAD",
			"demo_value":   "192.168.1.1",
			"description":  "ClientIP",
		}),
		testAccCheckApigatewayApiSystemParameter(resourceId, "CaClientIp", "192.168.1.1", "ClientIP"),
	)

	workingDir := t.TempDir()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		WorkingDir:   workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api system parameters",
					"auth_type":   "APP",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":         "tf_testAcc_api system parameters",
						"system_parameters.#": "1",
					}),
					testAccCaptureApigatewayApiId(resourceId, &apiResourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// The configuration leaves demo_value and description unset
				// while the gateway fills its built-in defaults: the plan must
				// stay empty instead of treating the server defaults as drift.
				Config: testAccConfig(map[string]interface{}{}),
				Check:  storedDefaultsCheck,
			},
			{
				// Explicitly changing only the system parameter description
				// after the gateway assigned its built-in value is rejected
				// with a clear plan error instead of being silently ignored.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
						"description":  "AnotherDesc",
					}},
				}),
				ExpectError: regexp.MustCompile(`API Gateway assigns the built-in description`),
			},
			{
				// Explicitly changing only demo_value after the first
				// non-empty value is stored is rejected the same way.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
						"demo_value":   "192.168.1.2",
					}},
				}),
				ExpectError: regexp.MustCompile(`demo_value is write-once`),
			},
			{
				// A demo_value that is unknown at plan time (a computed
				// reference resolved at apply) must keep the diff instead of
				// vanishing during planning.
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    demo_value   = uuid()
  }`, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// At apply the unknown resolves to a different value; the
				// write-once guard must fail before ModifyApi is called.
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    demo_value   = uuid()
  }`, ""),
				ExpectError: regexp.MustCompile(`demo_value is write-once`),
			},
			{
				// The rejected apply left the stored value untouched.
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    demo_value   = "192.168.1.1"
    description  = "ClientIP"
  }`, ""),
				PreConfig: verifyRejectedUpdate,
				Check:     storedDefaultsCheck,
			},
			{
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    description  = uuid()
  }`, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    description  = uuid()
  }`, ""),
				ExpectError: regexp.MustCompile(`API Gateway assigns the built-in description`),
			},
			{
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    demo_value   = "192.168.1.1"
    description  = "ClientIP"
  }`, ""),
				PreConfig: verifyRejectedUpdate,
				Check:     storedDefaultsCheck,
			},
			{
				// An unknown value that resolves to the stored value is a
				// legal path and must converge without an error.
				Config: buildConfig(`system_parameters {
    name         = "CaClientIp"
    name_service = "clientIp"
    in           = "HEAD"
    demo_value   = local.same_demo
  }`, fmt.Sprintf(`resource "alicloud_api_gateway_group" "anchor" {
  name        = "tf_testAccApiGatewayApiSysAnchor_%d"
  description = "tf_testAcc_api anchor"
}

locals {
  same_demo = length(alicloud_api_gateway_group.anchor.id) > 0 ? "192.168.1.1" : "192.168.1.1"
}`, rand)),
				Check: storedDefaultsCheck,
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// Omitting the fields again keeps the stored server defaults
				// without any update.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
					}},
				}),
				Check: storedDefaultsCheck,
			},
			{
				// Configuring the stored built-in values explicitly is accepted
				// and stays a no-op.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
						"demo_value":   "192.168.1.1",
						"description":  "ClientIP",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "system_parameters.*", map[string]string{
						"name":        "CaClientIp",
						"demo_value":  "192.168.1.1",
						"description": "ClientIP",
					}),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// The imported state matches the omitted fields without any
				// follow-up update.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
					}},
				}),
				PlanOnly: true,
			},
			{
				// The imported explicit defaults also produce an empty plan.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
						"demo_value":   "192.168.1.1",
						"description":  "ClientIP",
					}},
				}),
				PlanOnly: true,
			},
			{
				// A dynamic block evaluating to an empty collection clears the
				// stored system parameters on the next update.
				Config: buildConfig(`dynamic "system_parameters" {
    for_each = []
    content {
      name         = "CaClientIp"
      name_service = "clientIp"
      in           = "HEAD"
    }
  }`, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "system_parameters.#", "0"),
					testAccCheckApigatewayApiSystemParameterAbsent(resourceId, "CaClientIp"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// Recreate a stored system parameter before checking the whole
				// block removal path.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": []map[string]interface{}{{
						"name":         "CaClientIp",
						"name_service": "clientIp",
						"in":           "HEAD",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "system_parameters.#", "1"),
					testAccCheckApigatewayApiSystemParameter(resourceId, "CaClientIp", "192.168.1.1", "ClientIP"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// Removing the whole block clears the stored system
				// parameters on the next update, matching a plain optional
				// set.
				Config: testAccConfig(map[string]interface{}{
					"system_parameters": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "system_parameters.#", "0"),
					testAccCheckApigatewayApiSystemParameterAbsent(resourceId, "CaClientIp"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_openIdConnectConfigGatewayValidation(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiOpenIdVal_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)
	decodedKey := strings.ReplaceAll(testApigatewayApiOpenIdPublicKey, "\\n", "\n")
	apiResourceId := ""
	unchangedOpenId := map[string]string{
		"open_id_api_type":    "IDTOKEN",
		"id_token_param_name": "id_token",
		"public_key_id":       "tf-test-open-id-key",
		"public_key":          decodedKey,
	}
	verifyRejectedUpdate := func() {
		if apiResourceId == "" {
			t.Fatal("api resource id was not captured from the created state")
		}
		if err := testAccVerifyApigatewayApiOpenIdRemote(apiResourceId, "tf_testAcc_api openid validation", unchangedOpenId); err != nil {
			t.Fatalf("rejected update wrote partial state: %s", err)
		}
	}
	unchangedCheck := func() resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "description", "tf_testAcc_api openid validation"),
			testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId, map[string]string{
				"open_id_api_type":    "IDTOKEN",
				"id_token_param_name": "id_token",
				"public_key_id":       "tf-test-open-id-key",
				"public_key":          decodedKey,
			}),
		)
	}
	validConfig := func(changes map[string]interface{}) string {
		config := map[string]interface{}{
			"name":        "${alicloud_api_gateway_group.default.name}",
			"group_id":    "${alicloud_api_gateway_group.default.id}",
			"description": "tf_testAcc_api openid validation",
			"auth_type":   "APPOPENID",
			"request_config": []map[string]interface{}{{
				"protocol": "HTTP",
				"method":   "GET",
				"path":     "/test/path",
				"mode":     "MAPPING",
			}},
			"service_type": "HTTP",
			"http_service_config": []map[string]interface{}{{
				"address":   "http://apigateway-backend.alicloudapi.com:8080",
				"method":    "GET",
				"path":      "/web/cloudapi",
				"timeout":   20,
				"aone_name": "cloudapi-openapi",
			}},
			"open_id_connect_config": []map[string]interface{}{{
				"open_id_api_type":    "IDTOKEN",
				"id_token_param_name": "id_token",
				"public_key_id":       "tf-test-open-id-key",
				"public_key":          testApigatewayApiOpenIdPublicKey,
			}},
		}
		for k, v := range changes {
			config[k] = v
		}
		return testAccConfig(config)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: validConfig(nil),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auth_type": "APPOPENID", "description": "tf_testAcc_api openid validation"}),
					testAccCaptureApigatewayApiId(resourceId, &apiResourceId),
					unchangedCheck(),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: validConfig(map[string]interface{}{
					"description": "tf_testAcc_api openid partial write",
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
					}},
				}),
				ExpectError: regexp.MustCompile(`MissingPublicKey\b`),
			},
			{
				// The rejected update must not have written the accompanying
				// description or altered the stored OpenID settings.
				Config:    validConfig(nil),
				PreConfig: verifyRejectedUpdate,
				Check:     unchangedCheck(),
			},
			{
				Config: validConfig(map[string]interface{}{
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type": "BUSINESS",
					}},
				}),
				ExpectError: regexp.MustCompile(`MissingIdTokenParamName`),
			},
			{
				Config:    validConfig(nil),
				PreConfig: verifyRejectedUpdate,
				Check:     unchangedCheck(),
			},
			{
				Config: validConfig(map[string]interface{}{
					"open_id_connect_config": []map[string]interface{}{{
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          testApigatewayApiOpenIdPublicKey,
					}},
				}),
				ExpectError: regexp.MustCompile(`InvalidOpenIdApiType`),
			},
			{
				Config:    validConfig(nil),
				PreConfig: verifyRejectedUpdate,
				Check:     unchangedCheck(),
			},
			{
				Config: validConfig(map[string]interface{}{
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "BOGUS",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          testApigatewayApiOpenIdPublicKey,
					}},
				}),
				ExpectError: regexp.MustCompile(`(?s)InvalidOpenIdApiType.*BOGUS`),
			},
			{
				Config:    validConfig(nil),
				PreConfig: verifyRejectedUpdate,
				Check:     unchangedCheck(),
			},
			{
				// auth_type is unknown during planning (uuid() resolves to APP)
				// while the OpenID block is declared: the plan-time guard is
				// skipped and the apply-time guard must reject the write.
				Config: strings.Replace(validConfig(map[string]interface{}{
					"auth_type": "__UNKNOWN_APP__",
					"open_id_connect_config": []map[string]interface{}{{
						"open_id_api_type":    "IDTOKEN",
						"id_token_param_name": "id_token",
						"public_key_id":       "tf-test-open-id-key",
						"public_key":          testApigatewayApiOpenIdPublicKey,
					}},
				}), `"__UNKNOWN_APP__"`, `uuid() == "" ? "APP" : "APP"`, 1),
				ExpectError: regexp.MustCompile(`open_id_connect_config can only be declared when auth_type is APPOPENID, got "APP"`),
			},
			{
				Config:    validConfig(nil),
				PreConfig: verifyRejectedUpdate,
				Check:     unchangedCheck(),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckApigatewayApiSystemParameter(resourceId, name, expectDemoValue, expectDescription string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		systemParameters, _ := objectRaw["SystemParameters"].(map[string]interface{})
		list, _ := systemParameters["SystemParameter"].([]interface{})
		for _, item := range list {
			m, _ := item.(map[string]interface{})
			if m["ParameterName"] != name {
				continue
			}
			demoValue, _ := m["DemoValue"].(string)
			description, _ := m["Description"].(string)
			if demoValue != expectDemoValue {
				return fmt.Errorf("expected remote system parameter %s DemoValue %q, got %q (full %#v)", name, expectDemoValue, demoValue, m)
			}
			if description != expectDescription {
				return fmt.Errorf("expected remote system parameter %s Description %q, got %q (full %#v)", name, expectDescription, description, m)
			}
			return nil
		}
		return fmt.Errorf("system parameter %s not found in remote response %#v", name, systemParameters)
	}
}

func testAccCheckApigatewayApiSystemParameterAbsent(resourceId, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		systemParameters, _ := objectRaw["SystemParameters"].(map[string]interface{})
		list, _ := systemParameters["SystemParameter"].([]interface{})
		for _, item := range list {
			m, _ := item.(map[string]interface{})
			if m["ParameterName"] == name {
				return fmt.Errorf("expected remote system parameter %s to be removed, got %#v", name, m)
			}
		}
		return nil
	}
}

func testAccCheckApigatewayApiDisableInternet(resourceId string, expected bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		value, ok := objectRaw["DisableInternet"]
		if !ok {
			return fmt.Errorf("DisableInternet not found in remote response %#v", objectRaw)
		}
		if fmt.Sprintf("%v", value) != fmt.Sprintf("%v", expected) {
			return fmt.Errorf("expected remote DisableInternet %v, got %v", expected, value)
		}
		return nil
	}
}

func checkRequestParametersAttr(resourceID, key, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceID]
		if !ok {
			return fmt.Errorf("not found: %s", resourceID)
		}

		for k, v := range rs.Primary.Attributes {
			if !strings.HasPrefix(k, key) {
				continue
			}
			// "x.0.name" must not match "x.0.name_service": only the exact key
			// or a nested child ("."/"#" boundary) counts, so sibling attributes
			// sharing the prefix are ignored.
			if len(k) > len(key) && k[len(key)] != '.' && k[len(key)] != '#' {
				continue
			}
			if v != expected {
				return fmt.Errorf("%s: Attribute '%s' expected '%s', got '%s'", resourceID, key, expected, v)
			}
		}

		return nil
	}
}

func TestAccAliCloudApigatewayApi_requestParameterMultiLocation(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiMultiLocation_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)
	workingDir := t.TempDir()

	elementsCheck := func(expectQueryMaxLength, expectHeadMin, expectHeadMax string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "request_parameters.#", "2"),
			resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
				"name":         "query_token",
				"in":           "QUERY",
				"type":         "STRING",
				"required":     "OPTIONAL",
				"in_service":   "QUERY",
				"name_service": "query_token",
				"description":  "query token",
				"max_length":   expectQueryMaxLength,
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceId, "request_parameters.*", map[string]string{
				"name":         "header_token",
				"in":           "HEAD",
				"type":         "INT",
				"required":     "OPTIONAL",
				"in_service":   "HEAD",
				"name_service": "header_token",
				"demo_value":   "7",
				"min_value":    expectHeadMin,
				"max_value":    expectHeadMax,
			}),
			testAccCheckApigatewayApiRemoteRequestParameter(resourceId, "query_token", "QUERY", map[string]string{
				"type":        "STRING",
				"required":    "OPTIONAL",
				"description": "query token",
				"max_length":  expectQueryMaxLength,
			}),
			testAccCheckApigatewayApiRemoteRequestParameter(resourceId, "header_token", "HEAD", map[string]string{
				"type":       "INT",
				"required":   "OPTIONAL",
				"demo_value": "7",
				"min_value":  expectHeadMin,
				"max_value":  expectHeadMax,
			}),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		WorkingDir:   workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"request_parameters": []map[string]interface{}{
						{
							"name":         "query_token",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "query_token",
							"description":  "query token",
							"max_length":   16,
						},
						{
							"name":         "header_token",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "HEAD",
							"in_service":   "HEAD",
							"name_service": "header_token",
							"demo_value":   "7",
							"min_value":    2,
							"max_value":    9,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"request_parameters.#": "2"}),
					elementsCheck("16", "2", "9"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				Config: testAccConfig(map[string]interface{}{
					"request_parameters": []map[string]interface{}{
						{
							"name":         "query_token",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "query_token",
							"description":  "query token",
							"max_length":   32,
						},
						{
							"name":         "header_token",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "HEAD",
							"in_service":   "HEAD",
							"name_service": "header_token",
							"demo_value":   "7",
							"min_value":    3,
							"max_value":    12,
						},
					},
				}),
				Check: elementsCheck("32", "3", "12"),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				Config: testAccConfig(map[string]interface{}{
					"request_parameters": []map[string]interface{}{
						{
							"name":         "query_token",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "query_token",
							"description":  "query token",
							"max_length":   32,
						},
						{
							"name":         "header_token",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "HEAD",
							"in_service":   "HEAD",
							"name_service": "header_token",
							"demo_value":   "7",
							"min_value":    3,
							"max_value":    12,
						},
					},
				}),
				PlanOnly: true,
			},
			{
				// The gateway rejects two request parameters sharing the same
				// API parameter name even when their locations differ, so the
				// duplicate-name form is not a creatable cloud state; the
				// provider still pairs the request and service sides by
				// name + location when reading.
				Config: testAccConfig(map[string]interface{}{
					"request_parameters": []map[string]interface{}{
						{
							"name":         "dup_token",
							"type":         "STRING",
							"required":     "OPTIONAL",
							"in":           "QUERY",
							"in_service":   "QUERY",
							"name_service": "dup_query",
						},
						{
							"name":         "dup_token",
							"type":         "INT",
							"required":     "OPTIONAL",
							"in":           "HEAD",
							"in_service":   "HEAD",
							"name_service": "dup_header",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`DuplicateRequestParamaters|Duplicate`),
			},
		},
	})
}

func TestAccAliCloudApigatewayApi_errorCodeSamplesComputed(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApiSamples_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceApigatewayApiConfigDependence)
	workingDir := t.TempDir()
	buildConfig := func(errorCodeSamplesBody, extraResources string) string {
		return fmt.Sprintf(`
%s

%s

resource "alicloud_api_gateway_api" "default" {
  name        = alicloud_api_gateway_group.default.name
  group_id    = alicloud_api_gateway_group.default.id
  description = "tf_testAcc_api description"
  auth_type   = "APP"

  request_config {
    protocol = "HTTP"
    method   = "GET"
    path     = "/test/path"
    mode     = "MAPPING"
  }

  service_type = "HTTP"

  http_service_config {
    address   = "http://apigateway-backend.alicloudapi.com:8080"
    method    = "GET"
    path      = "/web/cloudapi"
    timeout   = 20
    aone_name = "cloudapi-openapi"
  }

  %s
}
`, resourceApigatewayApiConfigDependence(name), extraResources, errorCodeSamplesBody)
	}

	extraGroupConfig := fmt.Sprintf(`resource "alicloud_api_gateway_group" "extra" {
  name        = "tf_testAccApiGatewayApiSamplesExtra_%d"
  description = "tf_testAcc_api samples extra"
}`, rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		WorkingDir:   workingDir,
		Steps: []resource.TestStep{
			{
				// The sample code references the computed id of the group
				// created in the same plan: it is unknown during planning, the
				// set must not be suppressed as empty and the resolved sample
				// must reach the CreateApi request.
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api description",
					"auth_type":   "APP",
					"request_config": []map[string]interface{}{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]interface{}{{
						"address":   "http://apigateway-backend.alicloudapi.com:8080",
						"method":    "GET",
						"path":      "/web/cloudapi",
						"timeout":   20,
						"aone_name": "cloudapi-openapi",
					}},
					"error_code_samples": []map[string]interface{}{{
						"code":    "${alicloud_api_gateway_group.default.id}",
						"message": "computed-msg",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"error_code_samples.#": "1"}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"message": "computed-msg",
					}),
					testAccCheckApigatewayApiErrorCodeSamples(resourceId, "computed-msg"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// An unknown message (the id of a group created in this step)
				// resolves at apply and the update must send the new sample.
				Config: buildConfig(`error_code_samples {
    code    = "400"
    message = alicloud_api_gateway_group.extra.id
  }`, extraGroupConfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"error_code_samples.#": "1"}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "error_code_samples.*", map[string]string{
						"code": "400",
					}),
					testAccCheckApigatewayApiErrorCodeSamplesMatchesRemote(resourceId),
					testAccCheckApigatewayApiErrorCodeSamplesMessageChanged(resourceId, "computed-msg"),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			testAccPersistApiGatewayApiImport(resourceId, workingDir, nil),
			{
				// An explicit empty set (a dynamic block evaluating to an empty
				// collection) is treated as unmanaged and keeps the remote
				// samples.
				Config: buildConfig(`dynamic "error_code_samples" {
    for_each = []
    content {
      code    = "400"
      message = "unused"
    }
  }`, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"error_code_samples.#": "1"}),
					testAccCheckApigatewayApiErrorCodeSamplesMatchesRemote(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the attribute also keeps the remote samples.
				Config: testAccConfig(map[string]interface{}{
					"error_code_samples": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"error_code_samples.#": "1"}),
					testAccCheckApigatewayApiErrorCodeSamplesMatchesRemote(resourceId),
				),
			},
			{RefreshState: true, ExpectNonEmptyPlan: true},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccRemoveApiGatewayApiFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate api gateway api test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one api gateway api test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read api gateway api test state: %w", err)
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode api gateway api test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode api gateway api test state resources: %w", err)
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
			return fmt.Errorf("decode api gateway api test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_api_gateway_api" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_api_gateway_api.default state entry, got %d", removed)
	}
	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode api gateway api test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode api gateway api test state: %w", err)
	}
	stateInfo, err := os.Stat(statePath)
	if err != nil {
		return fmt.Errorf("stat api gateway api test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(statePath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary api gateway api test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary api gateway api test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary api gateway api test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary api gateway api test state: %w", err)
	}
	return os.Rename(temporaryStatePath, statePath)
}

// The persistent-import steps share the test working directory, whose state
// still manages the API from the previous step; terraform import refuses an
// address the state already owns, so the entry is removed right before the
// CLI import takes it over.
func testAccPersistApiGatewayApiImport(resourceId, workingDir string, ignore []string) resource.TestStep {
	return resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: ignore,
		ImportStatePersist:      true,
		ImportStateIdFunc: func(state *terraform.State) (string, error) {
			rs, ok := state.RootModule().Resources[resourceId]
			if !ok || rs.Primary == nil || rs.Primary.ID == "" {
				return "", fmt.Errorf("resource %s is missing from the pre-import state", resourceId)
			}
			if err := testAccRemoveApiGatewayApiFromState(workingDir); err != nil {
				return "", err
			}
			return rs.Primary.ID, nil
		},
	}
}

func testAccCaptureApigatewayApiId(resourceId string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("not found: %s", resourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccVerifyApigatewayApiOpenIdRemote(apiId, expectedDescription string, expectedOpenId map[string]string) error {
	c := acctest.Provider.Meta().(*client.AliyunClient)
	objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(apiId)
	if err != nil {
		return fmt.Errorf("error describing api %s: %#v", apiId, err)
	}
	if got := apiGatewayRemoteValueString(objectRaw["Description"]); got != expectedDescription {
		return fmt.Errorf("remote Description = %q, want %q", got, expectedDescription)
	}
	config, _ := objectRaw["OpenIdConnectConfig"].(map[string]interface{})
	actual := map[string]string{}
	for field, key := range map[string]string{
		"open_id_api_type":    "OpenIdApiType",
		"id_token_param_name": "IdTokenParamName",
		"public_key_id":       "PublicKeyId",
		"public_key":          "PublicKey",
	} {
		if v := apiGatewayRemoteValueString(config[key]); v != "" {
			actual[field] = v
		}
	}
	want := map[string]string{}
	for k, v := range expectedOpenId {
		if v != "" {
			want[k] = v
		}
	}
	if !reflect.DeepEqual(actual, want) {
		return fmt.Errorf("remote OpenIdConnectConfig = %#v, want %#v (raw %#v)", actual, want, objectRaw["OpenIdConnectConfig"])
	}
	return nil
}

func testAccVerifyApigatewayApiSystemParameterRemote(apiId, name, expectDemoValue, expectDescription string) error {
	c := acctest.Provider.Meta().(*client.AliyunClient)
	objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(apiId)
	if err != nil {
		return fmt.Errorf("error describing api %s: %#v", apiId, err)
	}
	for _, item := range apiGatewayRemoteList(objectRaw, "SystemParameters", "SystemParameter") {
		m, _ := item.(map[string]interface{})
		if apiGatewayRemoteValueString(m["ParameterName"]) != name {
			continue
		}
		if got := apiGatewayRemoteValueString(m["DemoValue"]); got != expectDemoValue {
			return fmt.Errorf("remote system parameter %s DemoValue = %q, want %q", name, got, expectDemoValue)
		}
		if got := apiGatewayRemoteValueString(m["Description"]); got != expectDescription {
			return fmt.Errorf("remote system parameter %s Description = %q, want %q", name, got, expectDescription)
		}
		return nil
	}
	return fmt.Errorf("remote system parameter %s not found (raw %#v)", name, objectRaw["SystemParameters"])
}

func apiGatewayRemoteValueString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	}
	return fmt.Sprintf("%v", v)
}

func apiGatewayRemoteList(source map[string]interface{}, outer, inner string) []interface{} {
	m, ok := source[outer].(map[string]interface{})
	if !ok {
		return nil
	}
	list, ok := m[inner].([]interface{})
	if !ok {
		return nil
	}
	return list
}

func apiGatewayStateSetElements(attrs map[string]string, prefix string) []map[string]string {
	keyPrefix := prefix + "."
	elements := map[string]map[string]string{}
	for k, v := range attrs {
		if !strings.HasPrefix(k, keyPrefix) {
			continue
		}
		rest := k[len(keyPrefix):]
		dot := strings.Index(rest, ".")
		if dot <= 0 {
			continue
		}
		index := rest[:dot]
		field := rest[dot+1:]
		if elements[index] == nil {
			elements[index] = map[string]string{}
		}
		elements[index][field] = v
	}
	result := make([]map[string]string, 0, len(elements))
	for _, elem := range elements {
		result = append(result, elem)
	}
	return result
}

func apiGatewayNormalizeSetElements(elements []map[string]string, fields []string, boolFields map[string]bool) []map[string]string {
	normalized := make([]map[string]string, 0, len(elements))
	for _, elem := range elements {
		out := make(map[string]string, len(fields))
		for _, field := range fields {
			value, ok := elem[field]
			if !ok {
				if boolFields[field] {
					value = "false"
				}
			}
			out[field] = value
		}
		normalized = append(normalized, out)
	}
	return normalized
}

func apiGatewaySetSignature(elements []map[string]string) string {
	parts := make([]string, 0, len(elements))
	for _, elem := range elements {
		keys := make([]string, 0, len(elem))
		for k := range elem {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		pairs := make([]string, 0, len(keys))
		for _, k := range keys {
			pairs = append(pairs, fmt.Sprintf("%s=%q", k, elem[k]))
		}
		parts = append(parts, strings.Join(pairs, ","))
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func apiGatewayCompareSetAttr(resourceId, attr string, attrs map[string]string, want []map[string]string, fields []string, boolFields map[string]bool) error {
	got := apiGatewayNormalizeSetElements(apiGatewayStateSetElements(attrs, attr), fields, boolFields)
	want = apiGatewayNormalizeSetElements(want, fields, boolFields)
	if apiGatewaySetSignature(got) != apiGatewaySetSignature(want) {
		return fmt.Errorf("%s: %s = %s, want %s from DescribeApi", resourceId, attr, apiGatewaySetSignature(got), apiGatewaySetSignature(want))
	}
	return nil
}

func testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		log.Printf("[DEBUG] DescribeApi %s ResultBodyModel=%v RequestConfig=%v BackendConfig=%v DeployedInfos=%v ServiceParameters=%v ServiceParametersMap=%v ResultDescriptions=%v",
			rs.Primary.ID, objectRaw["ResultBodyModel"], objectRaw["RequestConfig"], objectRaw["BackendConfig"],
			objectRaw["DeployedInfos"], objectRaw["ServiceParameters"], objectRaw["ServiceParametersMap"], objectRaw["ResultDescriptions"])

		attrs := rs.Primary.Attributes
		if got, want := attrs["result_body_model"], apiGatewayRemoteValueString(objectRaw["ResultBodyModel"]); got != want {
			return fmt.Errorf("result_body_model = %q, want %q from DescribeApi", got, want)
		}
		requestConfig, _ := objectRaw["RequestConfig"].(map[string]interface{})
		if got, want := attrs["request_config.0.body_model"], apiGatewayRemoteValueString(requestConfig["BodyModel"]); got != want {
			return fmt.Errorf("request_config.0.body_model = %q, want %q from DescribeApi", got, want)
		}
		backendName := ""
		if backendConfig, ok := objectRaw["BackendConfig"].(map[string]interface{}); ok {
			backendName = apiGatewayRemoteValueString(backendConfig["BackendName"])
		}
		if got := attrs["backend_name"]; got != backendName {
			return fmt.Errorf("backend_name = %q, want %q from DescribeApi", got, backendName)
		}

		var wantDeployedInfos []map[string]string
		for _, item := range apiGatewayRemoteList(objectRaw, "DeployedInfos", "DeployedInfo") {
			m, _ := item.(map[string]interface{})
			wantDeployedInfos = append(wantDeployedInfos, map[string]string{
				"stage_name":        apiGatewayRemoteValueString(m["StageName"]),
				"effective_version": apiGatewayRemoteValueString(m["EffectiveVersion"]),
				"deployed_status":   apiGatewayRemoteValueString(m["DeployedStatus"]),
			})
		}
		gotDeployedInfos := apiGatewayStateSetElements(attrs, "deployed_infos")
		for _, elem := range gotDeployedInfos {
			if elem["effective_version"] != "" {
				elem["effective_version"] = "<set>"
			}
		}
		for _, elem := range wantDeployedInfos {
			if elem["effective_version"] != "" {
				elem["effective_version"] = "<set>"
			}
		}
		gotDeployedInfos = apiGatewayNormalizeSetElements(gotDeployedInfos, []string{"stage_name", "effective_version", "deployed_status"}, nil)
		wantDeployedInfos = apiGatewayNormalizeSetElements(wantDeployedInfos, []string{"stage_name", "effective_version", "deployed_status"}, nil)
		if apiGatewaySetSignature(gotDeployedInfos) != apiGatewaySetSignature(wantDeployedInfos) {
			return fmt.Errorf("%s: deployed_infos = %s, want %s from DescribeApi", resourceId, apiGatewaySetSignature(gotDeployedInfos), apiGatewaySetSignature(wantDeployedInfos))
		}

		var wantServiceParameters []map[string]string
		for _, item := range apiGatewayRemoteList(objectRaw, "ServiceParameters", "ServiceParameter") {
			m, _ := item.(map[string]interface{})
			wantServiceParameters = append(wantServiceParameters, map[string]string{
				"service_parameter_name": apiGatewayRemoteValueString(m["ServiceParameterName"]),
				"location":               apiGatewayRemoteValueString(m["Location"]),
				"parameter_type":         apiGatewayRemoteValueString(m["ParameterType"]),
			})
		}
		if err := apiGatewayCompareSetAttr(resourceId, "service_parameters", attrs, wantServiceParameters,
			[]string{"service_parameter_name", "location", "parameter_type"}, nil); err != nil {
			return err
		}

		var wantServiceParameterMap []map[string]string
		for _, item := range apiGatewayRemoteList(objectRaw, "ServiceParametersMap", "ServiceParameterMap") {
			m, _ := item.(map[string]interface{})
			wantServiceParameterMap = append(wantServiceParameterMap, map[string]string{
				"request_parameter_name": apiGatewayRemoteValueString(m["RequestParameterName"]),
				"service_parameter_name": apiGatewayRemoteValueString(m["ServiceParameterName"]),
			})
		}
		if err := apiGatewayCompareSetAttr(resourceId, "service_parameters_map", attrs, wantServiceParameterMap,
			[]string{"request_parameter_name", "service_parameter_name"}, nil); err != nil {
			return err
		}

		var wantResultDescriptions []map[string]string
		for _, item := range apiGatewayRemoteList(objectRaw, "ResultDescriptions", "ResultDescription") {
			m, _ := item.(map[string]interface{})
			mandatory, _ := m["Mandatory"].(bool)
			hasChild, _ := m["HasChild"].(bool)
			wantResultDescriptions = append(wantResultDescriptions, map[string]string{
				"result_description_id": apiGatewayRemoteValueString(m["Id"]),
				"name":                  apiGatewayRemoteValueString(m["Name"]),
				"type":                  apiGatewayRemoteValueString(m["Type"]),
				"description":           apiGatewayRemoteValueString(m["Description"]),
				"mandatory":             strconv.FormatBool(mandatory),
				"has_child":             strconv.FormatBool(hasChild),
				"key":                   apiGatewayRemoteValueString(m["Key"]),
				"pid":                   apiGatewayRemoteValueString(m["Pid"]),
			})
		}
		if err := apiGatewayCompareSetAttr(resourceId, "result_descriptions", attrs, wantResultDescriptions,
			[]string{"result_description_id", "name", "type", "description", "mandatory", "has_child", "key", "pid"},
			map[string]bool{"mandatory": true, "has_child": true}); err != nil {
			return err
		}
		return nil
	}
}

func testAccCheckApigatewayApiRemoteRequestParameter(resourceId, name, location string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		matches := 0
		for _, item := range apiGatewayRemoteList(objectRaw, "RequestParameters", "RequestParameter") {
			m, _ := item.(map[string]interface{})
			if apiGatewayRemoteValueString(m["ApiParameterName"]) != name {
				continue
			}
			if !strings.EqualFold(apiGatewayRemoteValueString(m["Location"]), location) {
				continue
			}
			matches++
			actual := map[string]string{
				"type":          apiGatewayRemoteValueString(m["ParameterType"]),
				"required":      apiGatewayRemoteValueString(m["Required"]),
				"description":   apiGatewayRemoteValueString(m["Description"]),
				"default_value": apiGatewayRemoteValueString(m["DefaultValue"]),
				"demo_value":    apiGatewayRemoteValueString(m["DemoValue"]),
				"enum_value":    apiGatewayRemoteValueString(m["EnumValue"]),
				"min_value":     apiGatewayRemoteValueString(m["MinValue"]),
				"max_value":     apiGatewayRemoteValueString(m["MaxValue"]),
				"max_length":    apiGatewayRemoteValueString(m["MaxLength"]),
			}
			for k, want := range expected {
				if actual[k] != want {
					return fmt.Errorf("remote request parameter %s/%s %s = %q, want %q (raw %#v)", name, location, k, actual[k], want, m)
				}
			}
		}
		if matches != 1 {
			return fmt.Errorf("expected exactly one remote request parameter %s/%s, got %d (raw %#v)", name, location, matches, objectRaw["RequestParameters"])
		}
		return nil
	}
}

func testAccCheckApigatewayApiErrorCodeSamples(resourceId string, expectedMessages ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		remoteByMessage := map[string]string{}
		remoteCount := 0
		for _, item := range apiGatewayRemoteList(objectRaw, "ErrorCodeSamples", "ErrorCodeSample") {
			m, _ := item.(map[string]interface{})
			remoteCount++
			message := apiGatewayRemoteValueString(m["Message"])
			code := apiGatewayRemoteValueString(m["Code"])
			remoteByMessage[message] = code
		}
		if remoteCount != len(expectedMessages) {
			return fmt.Errorf("remote error_code_samples count = %d, want %d (raw %#v)", remoteCount, len(expectedMessages), objectRaw["ErrorCodeSamples"])
		}
		stateElements := apiGatewayStateSetElements(rs.Primary.Attributes, "error_code_samples")
		if len(stateElements) != len(expectedMessages) {
			return fmt.Errorf("state error_code_samples count = %d, want %d", len(stateElements), len(expectedMessages))
		}
		for _, message := range expectedMessages {
			remoteCode, ok := remoteByMessage[message]
			if !ok {
				return fmt.Errorf("remote error_code_samples missing message %q (raw %#v)", message, objectRaw["ErrorCodeSamples"])
			}
			if remoteCode == "" {
				return fmt.Errorf("remote error_code_samples message %q has empty code (raw %#v)", message, objectRaw["ErrorCodeSamples"])
			}
			found := false
			for _, elem := range stateElements {
				if elem["message"] == message {
					found = true
					if elem["code"] != remoteCode {
						return fmt.Errorf("state error_code_samples message %q code = %q, want remote %q", message, elem["code"], remoteCode)
					}
				}
			}
			if !found {
				return fmt.Errorf("state error_code_samples missing message %q (state %#v)", message, stateElements)
			}
		}
		return nil
	}
}

func testAccCheckApigatewayApiErrorCodeSamplesMatchesRemote(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		remoteElements := map[string]string{}
		for _, item := range apiGatewayRemoteList(objectRaw, "ErrorCodeSamples", "ErrorCodeSample") {
			m, _ := item.(map[string]interface{})
			remoteElements[apiGatewayRemoteValueString(m["Message"])] = apiGatewayRemoteValueString(m["Code"])
		}
		stateElements := apiGatewayStateSetElements(rs.Primary.Attributes, "error_code_samples")
		if len(stateElements) != len(remoteElements) {
			return fmt.Errorf("state error_code_samples count = %d, remote = %d (raw %#v)", len(stateElements), len(remoteElements), objectRaw["ErrorCodeSamples"])
		}
		for _, elem := range stateElements {
			code, ok := remoteElements[elem["message"]]
			if !ok || code != elem["code"] {
				return fmt.Errorf("state error_code_samples %#v does not match remote %#v (raw %#v)", elem, remoteElements, objectRaw["ErrorCodeSamples"])
			}
		}
		return nil
	}
}

func testAccCheckApigatewayApiErrorCodeSamplesMessageChanged(resourceId, oldMessage string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		elements := apiGatewayStateSetElements(rs.Primary.Attributes, "error_code_samples")
		if len(elements) != 1 {
			return fmt.Errorf("expected one error_code_samples element, got %#v", elements)
		}
		message := elements[0]["message"]
		if message == "" || message == oldMessage {
			return fmt.Errorf("error_code_samples message = %q, want a new non-empty value different from %q", message, oldMessage)
		}
		return nil
	}
}

func testAccCheckApigatewayApiOpenIdConnectConfigFields(resourceId string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource id is unset")
		}
		c := acctest.Provider.Meta().(*client.AliyunClient)
		objectRaw, err := apigateway.NewApiGatewayServiceV2(c).DescribeApiGatewayApi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error describing api %s: %#v", rs.Primary.ID, err)
		}
		log.Printf("[DEBUG] DescribeApi %s RequestConfig=%v OpenIdConnectConfig=%v", rs.Primary.ID, objectRaw["RequestConfig"], objectRaw["OpenIdConnectConfig"])
		config, _ := objectRaw["OpenIdConnectConfig"].(map[string]interface{})
		actual := map[string]string{}
		for field, key := range map[string]string{
			"open_id_api_type":    "OpenIdApiType",
			"id_token_param_name": "IdTokenParamName",
			"public_key_id":       "PublicKeyId",
			"public_key":          "PublicKey",
		} {
			if v := apiGatewayRemoteValueString(config[key]); v != "" {
				actual[field] = v
			}
		}
		want := map[string]string{}
		for k, v := range expected {
			if v != "" {
				want[k] = v
			}
		}
		if !reflect.DeepEqual(actual, want) {
			return fmt.Errorf("OpenIdConnectConfig = %#v, want %#v (raw %#v)", actual, want, objectRaw["OpenIdConnectConfig"])
		}
		return nil
	}
}

func testAccCheckApigatewayApiOpenIdFieldValue(resourceId, field, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		key := "open_id_connect_config.0." + field
		got := rs.Primary.Attributes[key]
		if got != expected {
			return fmt.Errorf("%s = %q, want %q (state %#v)", key, got, expected, rs.Primary.Attributes)
		}
		return nil
	}
}

func resourceApigatewayApiConfigDependence(name string) string {
	return fmt.Sprintf(`

	variable "name" {
	  default = "%s"
	}

	variable "apigateway_group_description_test" {
	  default = "tf_testAcc_api group description"
	}
	
	resource "alicloud_api_gateway_group" "default" {
	  name = "${var.name}"
	  description = "${var.apigateway_group_description_test}"
	}
	`, name)
}

func resourceApigatewayApiConfigDependence_vpc(name string) string {
	return fmt.Sprintf(`

	variable "name" {
	  default = "%s"
	}
	resource "alicloud_api_gateway_group" "default" {
	  name = "${var.name}"
	  description = "tf_testAcc_api group description"
	}

	resource "alicloud_api_gateway_vpc_access" "default" {
	  name = "${var.name}"
	  vpc_id = "${alicloud_vpc.default.id}"
	  instance_id = "${alicloud_instance.default.id}"
	  port = "8080"
	}

    resource "alicloud_api_gateway_vpc_access" "update" {
	  name = "${var.name}_update"
	  vpc_id = "${alicloud_vpc.default.id}"
	  instance_id = "${alicloud_instance.default.id}"
	  port = "8848"
	}
	%s
	
	`, name, ApigatewayVpcAccessConfigDependence)
}

func resourceapigatewayapiconfigdependenceBackend(name string) string {
	return fmt.Sprintf(`

	variable "name" {
	  default = "%s"
	}

	resource "alicloud_api_gateway_group" "default" {
	  name = "${var.name}"
	  description = "tf_testAcc_api group description"
	}

	resource "alicloud_api_gateway_backend" "default" {
	  backend_name = "${var.name}_backend"
	  backend_type = "HTTP"
	  description  = var.name
	}

	resource "alicloud_api_gateway_backend" "update" {
	  backend_name = "${var.name}_backend_update"
	  backend_type = "HTTP"
	  description  = var.name
	}
	`, name)
}

var apiGatewayApiMap = map[string]string{
	"name":                      acctest.CHECKSET,
	"group_id":                  acctest.CHECKSET,
	"description":               "tf_testAcc_api description",
	"auth_type":                 "APP",
	"request_config.0.protocol": "HTTP",
	"request_config.0.method":   "GET",
	"request_config.0.path":     acctest.CHECKSET,
	"request_config.0.mode":     "MAPPING",
	"service_type":              acctest.CHECKSET,
	"api_id":                    acctest.CHECKSET,
}

func TestAccAliCloudApigatewayApi_backend(t *testing.T) {
	var api *cloudapi.DescribeApiResponse
	resourceId := "alicloud_api_gateway_api.default"
	ra := acctest.ResourceAttrInit(resourceId, apiGatewayApiMap)
	serviceFunc := func() interface{} {
		return apigateway.NewCloudApiService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &api, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf_testAccApiGatewayApi_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceapigatewayapiconfigdependenceBackend)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        "${alicloud_api_gateway_group.default.name}",
					"group_id":    "${alicloud_api_gateway_group.default.id}",
					"description": "tf_testAcc_api backend_id",
					"auth_type":   "ANONYMOUS",
					"request_config": []map[string]string{{
						"protocol": "HTTP",
						"method":   "GET",
						"path":     "/test/path",
						"mode":     "MAPPING",
					}},
					"service_type": "HTTP",
					"http_service_config": []map[string]string{{
						"address": "",
						"method":  "GET",
						"path":    "/web/cloudapi",
						"timeout": "20",
					}},
					"backend_id":      "${alicloud_api_gateway_backend.default.id}",
					"backend_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":            name,
						"description":     "tf_testAcc_api backend_id",
						"auth_type":       "ANONYMOUS",
						"service_type":    "HTTP",
						"backend_id":      acctest.CHECKSET,
						"backend_enabled": "true",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "backend_name", "alicloud_api_gateway_backend.default", "backend_name"),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend_id": "${alicloud_api_gateway_backend.update.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backend_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "backend_name", "alicloud_api_gateway_backend.update", "backend_name"),
					testAccCheckApigatewayApiReadOnlyGovernanceAttributes(resourceId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend_enabled": "false",
					"http_service_config": []map[string]string{{
						"address": "http://apigateway-backend.alicloudapi.com",
						"method":  "GET",
						"path":    "/web/cloudapi",
						"timeout": "20",
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backend_enabled":               "false",
						"http_service_config.0.address": "http://apigateway-backend.alicloudapi.com",
					}),
				),
			},
		},
	})
}
