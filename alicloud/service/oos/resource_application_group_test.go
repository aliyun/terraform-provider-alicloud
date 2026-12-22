package oos_test

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oos"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudOOSApplicationGroup_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application_group.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplicationGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplicationgroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOOSApplicationGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"deploy_region_id":       os.Getenv("ALICLOUD_REGION"),
					"application_name":       "${alicloud_oos_application.default.id}",
					"application_group_name": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deploy_region_id":       acctest.CHECKSET,
						"application_name":       acctest.CHECKSET,
						"application_group_name": name,
						"import_tag_key":         "app-" + name,
						"import_tag_value":       name,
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

func TestAccAliCloudOOSApplicationGroup_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application_group.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplicationGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplicationgroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOOSApplicationGroupBasicDependence1)
	checkCmsGroupId := func(cmsResourceId string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s is not found in state", resourceId)
			}
			cms, ok := s.RootModule().Resources[cmsResourceId]
			if !ok {
				return fmt.Errorf("CMS Monitor Group %s is not found in state", cmsResourceId)
			}
			object, err := oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient)).DescribeOosApplicationGroup(rs.Primary.ID)
			if err != nil {
				return err
			}
			if got := fmt.Sprint(object["CmsGroupId"]); got != cms.Primary.ID {
				return fmt.Errorf("GetApplicationGroup CmsGroupId %q does not match CMS Monitor Group %q", got, cms.Primary.ID)
			}
			t.Logf("GetApplicationGroup response ApplicationGroup.CmsGroupId=%q matches %s", fmt.Sprint(object["CmsGroupId"]), cmsResourceId)
			return nil
		}
	}
	checkCmsGroupDestroy := func(cmsResourceId string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[cmsResourceId]
			if !ok {
				return fmt.Errorf("CMS Monitor Group %s is not found in state", cmsResourceId)
			}
			_, err := cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient)).DescribeCmsMonitorGroup(rs.Primary.ID)
			if err == nil {
				return fmt.Errorf("CMS Monitor Group %s still exists after destroy", rs.Primary.ID)
			}
			if !errs.NotFoundError(err) {
				return fmt.Errorf("checking CMS Monitor Group %s after destroy: %w", rs.Primary.ID, err)
			}
			t.Logf("DescribeMonitorGroups confirms CMS Monitor Group %s is absent after destroy", rs.Primary.ID)
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			rac.CheckResourceDestroy(),
			checkCmsGroupDestroy("alicloud_cms_monitor_group.default"),
			checkCmsGroupDestroy("alicloud_cms_monitor_group.replacement"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"deploy_region_id":       os.Getenv("ALICLOUD_REGION"),
					"description":            "${var.name}",
					"application_name":       "${alicloud_oos_application.default.id}",
					"application_group_name": "${var.name}",
					"import_tag_key":         "${var.name}",
					"import_tag_value":       "${var.name}",
					"cms_group_id":           "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deploy_region_id":       acctest.CHECKSET,
						"description":            name,
						"application_name":       acctest.CHECKSET,
						"application_group_name": name,
						"import_tag_key":         name,
						"import_tag_value":       name,
						"cms_group_id":           "",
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
					"deploy_region_id":       os.Getenv("ALICLOUD_REGION"),
					"description":            "${var.name}",
					"application_name":       "${alicloud_oos_application.default.id}",
					"application_group_name": name + "-cms",
					"import_tag_key":         name + "-cms",
					"import_tag_value":       name + "-cms",
					"cms_group_id":           "${alicloud_cms_monitor_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deploy_region_id":       acctest.CHECKSET,
						"description":            name,
						"application_name":       acctest.CHECKSET,
						"application_group_name": name + "-cms",
						"import_tag_key":         name + "-cms",
						"import_tag_value":       name + "-cms",
						"cms_group_id":           acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "cms_group_id", "alicloud_cms_monitor_group.default", "id"),
					checkCmsGroupId("alicloud_cms_monitor_group.default"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"cms_group_id": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cms_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "cms_group_id", "alicloud_cms_monitor_group.default", "id"),
					checkCmsGroupId("alicloud_cms_monitor_group.default"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"cms_group_id": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cms_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "cms_group_id", "alicloud_cms_monitor_group.default", "id"),
					checkCmsGroupId("alicloud_cms_monitor_group.default"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"cms_group_id": "${alicloud_cms_monitor_group.replacement.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cms_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "cms_group_id", "alicloud_cms_monitor_group.replacement", "id"),
					checkCmsGroupId("alicloud_cms_monitor_group.replacement"),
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

var AlicloudOOSApplicationGroupMap0 = map[string]string{
	"application_group_name": acctest.CHECKSET,
	"application_name":       acctest.CHECKSET,
}

func AlicloudOOSApplicationGroupBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}


data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_oos_application" "default" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  application_name  = var.name
  description       = var.name
  tags = {
    Created = "TF"
  }
}
`, name)
}

func AlicloudOOSApplicationGroupBasicDependence1(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_cms_monitor_group" "default" {
  monitor_group_name = var.name
}

resource "alicloud_cms_monitor_group" "replacement" {
  monitor_group_name = "${var.name}-replacement"
}
`, AlicloudOOSApplicationGroupBasicDependence0(name))
}

func TestUnitAlicloudOOSApplicationGroup(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_application_group"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_oos_application_group"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"deploy_region_id":       "deploy_region_id",
		"description":            "description",
		"application_name":       "MockApplicationName",
		"application_group_name": "application_group_name",
		"import_tag_key":         "import_tag_key",
		"import_tag_value":       "import_tag_value",
		"cms_group_id":           "cms_group_id",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	// Explicit test account fields keep the mocked lifecycle hermetic.
	t.Setenv("ALICLOUD_ACCESS_KEY", "test-access")
	t.Setenv("ALICLOUD_SECRET_KEY", "test-secret")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_ID", "1234567890123456")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"ApplicationGroup": map[string]interface{}{
			"Description":          "description",
			"DeployRegionId":       "deploy_region_id",
			"ImportTagKey":         "import_tag_key",
			"ImportTagValue":       "import_tag_value",
			"ApplicationGroupName": "application_group_name",
			"ApplicationName":      "MockApplicationName",
			"CmsGroupId":           "cms_group_id",
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_oos_application_group", "MockApplicationName"))
		},
		"TargetNotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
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
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosApplicationGroupCreate(d, rawClient)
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
		err := oos.ResourceAlicloudOosApplicationGroupCreate(d, rawClient)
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
		err := oos.ResourceAlicloudOosApplicationGroupCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint("MockApplicationName", ":", "Name"))

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosApplicationGroupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationGroupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		deleteCalls := 0
		getCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "DeleteApplicationGroup" {
				deleteCalls++
				return responseMock["DeleteNormal"]("")
			}
			getCalls++
			if getCalls == 1 {
				return map[string]interface{}{"ApplicationGroup": map[string]interface{}{"Status": "available"}}, nil
			}
			return map[string]interface{}{"ApplicationGroup": map[string]interface{}{"Status": "deleted"}}, nil
		})
		err := oos.ResourceAlicloudOosApplicationGroupDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 1, deleteCalls)
		assert.Equal(t, 2, getCalls)
	})
	t.Run("DeleteMockPollingThrottling", func(t *testing.T) {
		getCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "DeleteApplicationGroup" {
				return responseMock["DeleteNormal"]("")
			}
			getCalls++
			if getCalls == 1 {
				return responseMock["RetryError"]("Throttling")
			}
			return responseMock["TargetNotFoundError"]("EntityNotExists.ApplicationGroup")
		})
		err := oos.ResourceAlicloudOosApplicationGroupDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 2, getCalls)
	})
	t.Run("DeleteMockTargetAbsent", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return responseMock["TargetNotFoundError"]("EntityNotExists.ApplicationGroup")
		})
		err := oos.ResourceAlicloudOosApplicationGroupDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeOosApplicationGroupNotFound", func(t *testing.T) {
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
		err := oos.ResourceAlicloudOosApplicationGroupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeOosApplicationGroupAbnormal", func(t *testing.T) {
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
		err := oos.ResourceAlicloudOosApplicationGroupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}
