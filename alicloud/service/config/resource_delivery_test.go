package config_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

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
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudConfigDelivery_OSS(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	acctest.CheckoutSupportedRegions(t, true, tfconfig.CloudConfigSupportedRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependenceOSS)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name":                  "${var.name}",
					"delivery_channel_type":                  "OSS",
					"delivery_channel_target_arn":            "${local.bucket}",
					"description":                            "${var.name}",
					"configuration_snapshot":                 "true",
					"configuration_item_change_notification": "true",
					"delivery_snapshot_time":                 "08:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name":                  name,
						"delivery_channel_type":                  "OSS",
						"delivery_channel_target_arn":            acctest.CHECKSET,
						"description":                            name,
						"configuration_snapshot":                 "true",
						"configuration_item_change_notification": "true",
						"delivery_snapshot_time":                 "08:00Z",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name": name + "_update",
					}),
				),
			},
			importStep(),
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
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_target_arn": "${local.bucket_change}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_target_arn": acctest.CHECKSET,
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "0",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot": "false",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "true",
					"configuration_item_change_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot":                 "true",
						"configuration_item_change_notification": "false",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_snapshot_time": "16:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_snapshot_time": "16:00Z",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_snapshot_time": "09:30Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_snapshot_time": "09:30Z",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name":                  "${var.name}",
					"delivery_channel_target_arn":            "${local.bucket}",
					"description":                            "${var.name}",
					"configuration_snapshot":                 "true",
					"configuration_item_change_notification": "true",
					"delivery_snapshot_time":                 "09:30Z",
					"status":                                 "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name":                  name,
						"delivery_channel_target_arn":            acctest.CHECKSET,
						"description":                            name,
						"configuration_snapshot":                 "true",
						"configuration_item_change_notification": "true",
						"delivery_snapshot_time":                 "09:30Z",
						"status":                                 "1",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_snapshot_time": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_snapshot_time": "09:30Z",
					}),
					resource.TestCheckResourceAttr(resourceId, "delivery_snapshot_time", "09:30Z"),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}_retain",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":            name + "_retain",
						"delivery_snapshot_time": "09:30Z",
					}),
					resource.TestCheckResourceAttr(resourceId, "delivery_snapshot_time", "09:30Z"),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_snapshot_time": "12:15Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_snapshot_time": "12:15Z",
					}),
					resource.TestCheckResourceAttr(resourceId, "delivery_snapshot_time", "12:15Z"),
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

func TestAccAliCloudConfigDelivery_MNS(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	acctest.CheckoutSupportedRegions(t, true, tfconfig.CloudConfigSupportedRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependenceMNS)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name":                  "${var.name}",
					"delivery_channel_type":                  "MNS",
					"delivery_channel_target_arn":            "${local.mns}",
					"description":                            "${var.name}",
					"configuration_item_change_notification": "true",
					"non_compliant_notification":             "true",
					"delivery_channel_condition":             configDeliveryChannelCondition,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name":                  name,
						"delivery_channel_type":                  "MNS",
						"delivery_channel_target_arn":            acctest.CHECKSET,
						"description":                            name,
						"configuration_item_change_notification": "true",
						"non_compliant_notification":             "true",
						"delivery_channel_condition":             strings.Replace(strings.Replace(configDeliveryChannelCondition, `\n`, "\n", -1), `\"`, "\"", -1),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name": name + "_update",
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
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_target_arn": "${local.mns_change}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_target_arn": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification":             "true",
					"configuration_item_change_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification":             "true",
						"configuration_item_change_notification": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name":                  "${var.name}",
					"delivery_channel_target_arn":            "${local.mns}",
					"description":                            "${var.name}",
					"configuration_item_change_notification": "true",
					"non_compliant_notification":             "true",
					"status":                                 "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name":                  name,
						"delivery_channel_target_arn":            acctest.CHECKSET,
						"description":                            name,
						"configuration_item_change_notification": "true",
						"non_compliant_notification":             "true",
						"status":                                 "1",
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

func TestAccAliCloudConfigDelivery_SLS(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	acctest.CheckoutSupportedRegions(t, true, tfconfig.CloudConfigSupportedRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependenceSLS)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name":                  "${var.name}",
					"delivery_channel_type":                  "SLS",
					"delivery_channel_target_arn":            "${local.sls}",
					"description":                            "${var.name}",
					"non_compliant_notification":             "true",
					"configuration_item_change_notification": "true",
					"compliant_snapshot":                     "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name":                  name,
						"delivery_channel_type":                  "SLS",
						"delivery_channel_target_arn":            acctest.CHECKSET,
						"description":                            name,
						"non_compliant_notification":             "true",
						"configuration_item_change_notification": "true",
						"compliant_snapshot":                     "false",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name": name + "_update",
					}),
				),
			},
			importStep(),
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
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_target_arn": "${local.sls_change}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_target_arn": acctest.CHECKSET,
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "0",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification": "false",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification":             "true",
					"configuration_item_change_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification":             "true",
						"configuration_item_change_notification": "false",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"compliant_snapshot": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"compliant_snapshot": "true",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"compliant_snapshot": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"compliant_snapshot": "true",
					}),
					resource.TestCheckResourceAttr(resourceId, "compliant_snapshot", "true"),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}_retain",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":        name + "_retain",
						"compliant_snapshot": "true",
					}),
					resource.TestCheckResourceAttr(resourceId, "compliant_snapshot", "true"),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"compliant_snapshot": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"compliant_snapshot": "false",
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

var AlicloudConfigDeliveryMap0 = map[string]string{
	"configuration_item_change_notification": acctest.CHECKSET,
}

// The delivery channel requires an existing OSS bucket as its target. The
// original case assumed a pre-created static bucket, which is absent from the
// CI test account, so the Update step failed with DeliveryOSSBucketNotExists.
// Create the two buckets dynamically with the default provider (the same
// region the delivery channel itself runs in). The Config delivery channel
// accepts an OSS target in any region, so keeping the bucket in the default
// provider region avoids a cross-region provider alias: the OSS bucket Read
// (GetBucketCORS etc.) derives its endpoint from the default provider region
// and therefore always matches the bucket region, and the empty destroy config
// no longer misses a removed provider.alicloud.sh block. The target ARN region
// is derived from the bucket location so it follows ALICLOUD_REGION
// automatically instead of being hard-coded. force_destroy clears the
// configuration snapshot objects the channel writes into the bucket on destroy.
func AlicloudConfigDeliveryBasicDependenceOSS(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_account" "this" {}
locals {
  uid           = data.alicloud_account.this.id
  region        = replace(alicloud_oss_bucket.default.location, "oss-", "")
  bucket        = format("acs:oss:%%s:%%s:%%s", local.region, local.uid, alicloud_oss_bucket.default.id)
  bucket_change = format("acs:oss:%%s:%%s:%%s", local.region, local.uid, alicloud_oss_bucket.change.id)
}
resource "alicloud_oss_bucket" "default" {
  bucket        = "${var.name}"
  force_destroy = true
}
resource "alicloud_oss_bucket" "change" {
  bucket        = "${var.name}-change"
  force_destroy = true
}
`, name)
}

func AlicloudConfigDeliveryBasicDependenceMNS(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
data "alicloud_account" "this" {}
locals {
  uid          = data.alicloud_account.this.id
  mns	       = format("acs:mns:%[2]s:%%s:/topics/%%s",local.uid,alicloud_mns_topic.default.name)
  mns_change   = format("acs:mns:%[2]s:%%s:/topics/%%s",local.uid,alicloud_mns_topic.change.name)
}
resource "alicloud_mns_topic" "default" {
  name = var.name
}
resource "alicloud_mns_topic" "change" {
  name = format("%%s-change",var.name)
}

`, name, acctest.DefaultRegionToTest)
}

func AlicloudConfigDeliveryBasicDependenceSLS(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
data "alicloud_account" "this" {}
locals {
  uid          	   = data.alicloud_account.this.id
  sls	       	   = format("acs:log:%[2]s:%%s:project/%%s/logstore/%%s",local.uid,alicloud_log_project.this.name,alicloud_log_store.this.name)
  sls_change	   = format("acs:log:%[2]s:%%s:project/%%s/logstore/%%s",local.uid,alicloud_log_project.this.name,alicloud_log_store.change.name)
}
resource "alicloud_log_project" "this" {
  name = var.name
}
resource "alicloud_log_store" "this" {
  name = var.name
  project = alicloud_log_project.this.name
}
resource "alicloud_log_store" "change" {
  name = format("%%s-change",var.name)
  project = alicloud_log_project.this.name
}
`, name, acctest.DefaultRegionToTest)
}

const configDeliveryChannelCondition = `[\n{\n\"filterType\":\"ResourceType\",\n\"values\":[\n\"ACS::CEN::CenInstance\",\n],\n\"multiple\":true\n}\n]\n`

func TestUnitAlicloudConfigDelivery(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"delivery_channel_name":                  "CreateConfigDeliveryValue",
		"delivery_channel_type":                  "CreateConfigDeliveryValue",
		"delivery_channel_target_arn":            "CreateConfigDeliveryValue",
		"description":                            "CreateConfigDeliveryValue",
		"delivery_channel_condition":             "CreateConfigDeliveryValue",
		"oversized_data_oss_target_arn":          "CreateConfigDeliveryValue",
		"configuration_snapshot":                 true,
		"configuration_item_change_notification": true,
		"non_compliant_notification":             true,
		"status":                                 1,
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
		"DeliveryChannel": map[string]interface{}{
			"Status":                              1,
			"OversizedDataOSSTargetArn":           "CreateConfigDeliveryValue",
			"ConfigurationSnapshot":               true,
			"Description":                         "CreateConfigDeliveryValue",
			"DeliveryChannelId":                   "CreateConfigDeliveryValue",
			"DeliveryChannelName":                 "CreateConfigDeliveryValue",
			"DeliveryChannelTargetArn":            "CreateConfigDeliveryValue",
			"DeliveryChannelAssumeRoleArn":        "CreateConfigDeliveryValue",
			"DeliveryChannelType":                 "CreateConfigDeliveryValue",
			"DeliveryChannelCondition":            "CreateConfigDeliveryValue",
			"NonCompliantNotification":            true,
			"ConfigurationItemChangeNotification": true,
		},
	}
	CreateMockResponse := map[string]interface{}{
		"DeliveryChannelId": "CreateConfigDeliveryValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_config_delivery", errorCode))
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
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceDeliveryCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateConfigDeliveryChannel" {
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
		err := config.ResourceDeliveryCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(dInit.State(), nil)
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
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceDeliveryUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"delivery_channel_name":                  "UpdateConfigDeliveryValue",
		"delivery_channel_target_arn":            "UpdateConfigDeliveryValue",
		"description":                            "UpdateConfigDeliveryValue",
		"delivery_channel_condition":             "UpdateConfigDeliveryValue",
		"oversized_data_oss_target_arn":          "UpdateConfigDeliveryValue",
		"configuration_snapshot":                 false,
		"configuration_item_change_notification": false,
		"non_compliant_notification":             false,
		"status":                                 0,
	}
	diff, err := acctest.NewInstanceDiff("alicloud_config_delivery", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"DeliveryChannel": map[string]interface{}{
			"Status":                              0,
			"OversizedDataOSSTargetArn":           "UpdateConfigDeliveryValue",
			"ConfigurationSnapshot":               false,
			"Description":                         "UpdateConfigDeliveryValue",
			"DeliveryChannelName":                 "UpdateConfigDeliveryValue",
			"DeliveryChannelTargetArn":            "UpdateConfigDeliveryValue",
			"DeliveryChannelAssumeRoleArn":        "UpdateConfigDeliveryValue",
			"DeliveryChannelCondition":            "UpdateConfigDeliveryValue",
			"NonCompliantNotification":            false,
			"ConfigurationItemChangeNotification": false,
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateConfigDeliveryChannel" {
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
		err := config.ResourceDeliveryUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(dExisted.State(), nil)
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
	diff, err = acctest.NewInstanceDiff("alicloud_config_delivery", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetConfigDeliveryChannel" {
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
		err := config.ResourceDeliveryRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceDeliveryDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_config_delivery", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_delivery"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteConfigDeliveryChannel" {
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
		err := config.ResourceDeliveryDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// configDeliveryUnitTestClient points the Config RPC endpoint of a real client at
// an isolated HTTP fixture so the request assertions cover the actual transport
// serialization, not a pre-transport map.
func configDeliveryUnitTestClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	clientConfig := &tfconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		ClientConnectTimeout: 10000,
		ClientReadTimeout:    10000,
	}
	client, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("config", endpoint)
	return client
}

// TestUnitAlicloudConfigDeliveryCreateRequestFields drives the public Resource
// Diff/Apply path and captures the serialized Create request on an isolated HTTP
// fixture: omitted optional fields stay absent, explicit false/true are sent and
// a configured snapshot time is sent with its exact wire value.
func TestUnitAlicloudConfigDeliveryCreateRequestFields(t *testing.T) {
	type capturedRequest struct {
		action string
		form   url.Values
	}
	var mu sync.Mutex
	var requests []capturedRequest

	readResponse := map[string]interface{}{
		"DeliveryChannel": map[string]interface{}{
			"DeliveryChannelId":                   "dc-unit-1",
			"DeliveryChannelType":                 "SLS",
			"DeliveryChannelTargetArn":            "acs:log:cn-hangzhou:1511928242963727:project/p/logstore/l",
			"Status":                              1,
			"CompliantSnapshot":                   true,
			"DeliverySnapshotTime":                "04:00Z",
			"ConfigurationItemChangeNotification": true,
			"ConfigurationSnapshot":               true,
			"NonCompliantNotification":            false,
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		action := r.Form.Get("Action")
		form := make(url.Values, len(r.Form))
		for key, values := range r.Form {
			form[key] = append([]string(nil), values...)
		}
		mu.Lock()
		requests = append(requests, capturedRequest{action: action, form: form})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateConfigDeliveryChannel":
			_, _ = w.Write([]byte(`{"DeliveryChannelId":"dc-unit-1"}`))
		case "GetConfigDeliveryChannel":
			if err := json.NewEncoder(w).Encode(readResponse); err != nil {
				t.Errorf("encode read response: %v", err)
			}
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction", "Message": action})
		}
	}))
	defer server.Close()

	client := configDeliveryUnitTestClient(t, server)
	r := config.ResourceDelivery()
	ctx := context.Background()

	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"delivery_channel_type":       "SLS",
			"delivery_channel_target_arn": "acs:log:cn-hangzhou:1511928242963727:project/p/logstore/l",
			"status":                      "1",
		}
	}
	buildRawConfig := func(compliantSnapshot, deliverySnapshotTime cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"compliant_snapshot":          compliantSnapshot,
			"delivery_snapshot_time":      deliverySnapshotTime,
			"delivery_channel_type":       cty.StringVal("SLS"),
			"delivery_channel_target_arn": cty.StringVal("acs:log:cn-hangzhou:1511928242963727:project/p/logstore/l"),
			"status":                      cty.StringVal("1"),
		})
	}

	cases := []struct {
		name        string
		config      map[string]interface{}
		rawConfig   cty.Value
		wantPresent map[string]string
		wantAbsent  []string
	}{
		{
			name:       "unset_omits_both_fields",
			rawConfig:  buildRawConfig(cty.NullVal(cty.Bool), cty.NullVal(cty.String)),
			wantAbsent: []string{"CompliantSnapshot", "DeliverySnapshotTime"},
		},
		{
			name:        "compliant_snapshot_false_sent",
			config:      map[string]interface{}{"compliant_snapshot": false},
			rawConfig:   buildRawConfig(cty.False, cty.NullVal(cty.String)),
			wantPresent: map[string]string{"CompliantSnapshot": "false"},
			wantAbsent:  []string{"DeliverySnapshotTime"},
		},
		{
			name:        "compliant_snapshot_true_sent",
			config:      map[string]interface{}{"compliant_snapshot": true},
			rawConfig:   buildRawConfig(cty.True, cty.NullVal(cty.String)),
			wantPresent: map[string]string{"CompliantSnapshot": "true"},
			wantAbsent:  []string{"DeliverySnapshotTime"},
		},
		{
			name:        "delivery_snapshot_time_sent",
			config:      map[string]interface{}{"delivery_snapshot_time": "08:00Z"},
			rawConfig:   buildRawConfig(cty.NullVal(cty.Bool), cty.StringVal("08:00Z")),
			wantPresent: map[string]string{"DeliverySnapshotTime": "08:00Z"},
			wantAbsent:  []string{"CompliantSnapshot"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			requests = nil
			mu.Unlock()
			raw := baseConfig()
			for key, value := range tc.config {
				raw[key] = value
			}
			resourceConfig := sdkterraform.NewResourceConfigRaw(raw)
			diff, err := r.Diff(ctx, nil, resourceConfig, client)
			if err != nil {
				t.Fatalf("diff: %v", err)
			}
			if diff == nil {
				t.Fatal("create diff must not be nil")
			}
			// The protocol layer hands the evaluated configuration to Apply as the
			// diff RawConfig; the schema test helpers do not populate it.
			diff.RawConfig = tc.rawConfig
			state, diags := r.Apply(ctx, nil, diff, client)
			if diags.HasError() {
				t.Fatalf("apply: %v", diags)
			}
			if state == nil || state.ID != "dc-unit-1" {
				t.Fatalf("unexpected state after create: %#v", state)
			}

			mu.Lock()
			defer mu.Unlock()
			var form url.Values
			for _, request := range requests {
				if request.action == "CreateConfigDeliveryChannel" {
					form = request.form
				}
			}
			if form == nil {
				t.Fatal("no CreateConfigDeliveryChannel request captured")
			}
			for key, want := range tc.wantPresent {
				values, ok := form[key]
				if !ok || len(values) != 1 || values[0] != want {
					t.Fatalf("serialized create request %s = %#v, want exactly %q (form: %#v)", key, values, want, form)
				}
			}
			for _, key := range tc.wantAbsent {
				if values, ok := form[key]; ok {
					t.Fatalf("serialized create request must omit %s, got %#v", key, values)
				}
			}
		})
	}
}

// Test Config Delivery. >>> Resource test cases, automatically generated.
// Case 投递自动化测试-TF接入 7096
func TestAccAliCloudConfigDelivery_basic7096(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap7096)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	slsArnCheck, slsUpdateArnCheck, ossArnCheck, ossUpdateArnCheck := alicloudConfigDeliveryTargetArnChecks(resourceId, name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependence7096)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "true",
					"description":                            "资源用例-创建",
					"delivery_channel_name":                  "资源用例-创建",
					"delivery_channel_target_arn":            "${local.sls}",
					"configuration_item_change_notification": "true",
					"delivery_channel_type":                  "SLS",
					"oversized_data_oss_target_arn":          "${local.oss}",
					"non_compliant_notification":             "false",
					"delivery_channel_condition":             "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"1\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ACK::Cluster\\\"],\\\"multiple\\\":true}]",
					"status":                                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_type": "SLS",
					}),
					slsArnCheck,
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "资源用例-创建",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "资源用例-创建",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name": "资源用例-创建",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name": "资源用例-创建",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_item_change_notification": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_item_change_notification": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"oversized_data_oss_target_arn": "${local.oss}",
				}),
				Check: ossArnCheck,
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_condition": "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"1\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ACK::Cluster\\\"],\\\"multiple\\\":true}]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_condition": "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"1\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ACK::Cluster\"],\"multiple\":true}]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "资源用例-编辑",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "资源用例-编辑",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_name": "资源用例-编辑",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_name": "资源用例-编辑",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_target_arn": "${local.sls_update}",
				}),
				Check: slsUpdateArnCheck,
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_item_change_notification": "false",
					"configuration_snapshot":                 "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_item_change_notification": "false",
						"configuration_snapshot":                 "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"oversized_data_oss_target_arn": "${local.oss_update}",
				}),
				Check: ossUpdateArnCheck,
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"non_compliant_notification": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"non_compliant_notification": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delivery_channel_condition": "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"3\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ECS::Instance\\\"],\\\"multiple\\\":true}]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delivery_channel_condition": "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"3\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ECS::Instance\"],\"multiple\":true}]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "true",
					"description":                            "资源用例-创建",
					"delivery_channel_name":                  "资源用例-创建",
					"delivery_channel_target_arn":            "${local.sls}",
					"configuration_item_change_notification": "true",
					"delivery_channel_type":                  "SLS",
					"oversized_data_oss_target_arn":          "${local.oss}",
					"non_compliant_notification":             "false",
					"delivery_channel_condition":             "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"1\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ACK::Cluster\\\"],\\\"multiple\\\":true}]",
					"status":                                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot":                 "true",
						"description":                            "资源用例-创建",
						"delivery_channel_name":                  "资源用例-创建",
						"configuration_item_change_notification": "true",
						"delivery_channel_type":                  "SLS",
						"non_compliant_notification":             "false",
						"delivery_channel_condition":             "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"1\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ACK::Cluster\"],\"multiple\":true}]",
						"status":                                 "0",
					}),
					slsArnCheck,
					ossArnCheck,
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

var AlicloudConfigDeliveryMap7096 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudConfigDeliveryBasicDependence7096(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_account" "this" {}
locals {
  uid        = data.alicloud_account.this.id
  region     = "%[2]s"
  sls        = format("acs:log:%%s:%%s:project/%%s/logstore/%%s", local.region, local.uid, alicloud_log_project.this.project_name, alicloud_log_store.this.logstore_name)
  sls_update = format("acs:log:%%s:%%s:project/%%s/logstore/%%s", local.region, local.uid, alicloud_log_project.this.project_name, alicloud_log_store.update.logstore_name)
  oss        = format("acs:oss:%%s:%%s:%%s", local.region, local.uid, alicloud_oss_bucket.this.id)
  oss_update = format("acs:oss:%%s:%%s:%%s", local.region, local.uid, alicloud_oss_bucket.update.id)
}
resource "alicloud_log_project" "this" {
  project_name = var.name
}
resource "alicloud_log_store" "this" {
  logstore_name = format("%%s-log", var.name)
  project_name  = alicloud_log_project.this.project_name
}
resource "alicloud_log_store" "update" {
  logstore_name = format("%%s-update-log", var.name)
  project_name  = alicloud_log_project.this.project_name
}
resource "alicloud_oss_bucket" "this" {
  bucket        = format("%%s-oss", var.name)
  force_destroy = true
}
resource "alicloud_oss_bucket" "update" {
  bucket        = format("%%s-update-oss", var.name)
  force_destroy = true
}
`, name, acctest.DefaultRegionToTest)
}

// alicloudConfigDeliveryTargetArnCheck compares the whole target ARN against the
// exact value expected for the current test account, read back from
// data.alicloud_account.this in the same state. A region/name match with a
// different account must fail.
func alicloudConfigDeliveryTargetArnCheck(resourceId, attribute string, expectedArn func(account string) string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s is not present in state", resourceId)
		}
		accountState, ok := state.RootModule().Resources["data.alicloud_account.this"]
		if !ok || accountState.Primary == nil || accountState.Primary.Attributes["id"] == "" {
			return fmt.Errorf("current account id was not returned by data.alicloud_account.this")
		}
		account := accountState.Primary.Attributes["id"]
		want := expectedArn(account)
		if got := rs.Primary.Attributes[attribute]; got != want {
			return fmt.Errorf("%s %s = %q, want exact target ARN %q for current account %s", resourceId, attribute, got, want, account)
		}
		return nil
	}
}

func alicloudConfigDeliveryTargetArnChecks(resourceId, name string) (sls, slsUpdate, oss, ossUpdate resource.TestCheckFunc) {
	region := acctest.DefaultRegionToTest
	sls = alicloudConfigDeliveryTargetArnCheck(resourceId, "delivery_channel_target_arn", func(account string) string {
		return fmt.Sprintf("acs:log:%s:%s:project/%s/logstore/%s-log", region, account, name, name)
	})
	slsUpdate = alicloudConfigDeliveryTargetArnCheck(resourceId, "delivery_channel_target_arn", func(account string) string {
		return fmt.Sprintf("acs:log:%s:%s:project/%s/logstore/%s-update-log", region, account, name, name)
	})
	oss = alicloudConfigDeliveryTargetArnCheck(resourceId, "oversized_data_oss_target_arn", func(account string) string {
		return fmt.Sprintf("acs:oss:%s:%s:%s-oss", region, account, name)
	})
	ossUpdate = alicloudConfigDeliveryTargetArnCheck(resourceId, "oversized_data_oss_target_arn", func(account string) string {
		return fmt.Sprintf("acs:oss:%s:%s:%s-update-oss", region, account, name)
	})
	return
}

// Case 投递自动化测试-TF接入 7096  twin
func TestAccAliCloudConfigDelivery_basic7096_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap7096)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	slsArnCheck, _, ossArnCheck, _ := alicloudConfigDeliveryTargetArnChecks(resourceId, name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependence7096)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "true",
					"description":                            "资源用例-创建",
					"delivery_channel_name":                  "资源用例-创建",
					"delivery_channel_target_arn":            "${local.sls}",
					"configuration_item_change_notification": "true",
					"delivery_channel_type":                  "SLS",
					"oversized_data_oss_target_arn":          "${local.oss}",
					"non_compliant_notification":             "false",
					"delivery_channel_condition":             "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"1\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ACK::Cluster\\\"],\\\"multiple\\\":true}]",
					"status":                                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot":                 "true",
						"description":                            "资源用例-创建",
						"delivery_channel_name":                  "资源用例-创建",
						"configuration_item_change_notification": "true",
						"delivery_channel_type":                  "SLS",
						"non_compliant_notification":             "false",
						"delivery_channel_condition":             "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"1\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ACK::Cluster\"],\"multiple\":true}]",
						"status":                                 "0",
					}),
					slsArnCheck,
					ossArnCheck,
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

// Case 投递自动化测试-TF接入 7096  raw
func TestAccAliCloudConfigDelivery_basic7096_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_delivery.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudConfigDeliveryMap7096)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigDelivery")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigdelivery%d", acctest.DefaultRegionToTest, rand)
	slsArnCheck, slsUpdateArnCheck, ossArnCheck, ossUpdateArnCheck := alicloudConfigDeliveryTargetArnChecks(resourceId, name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudConfigDeliveryBasicDependence7096)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "true",
					"description":                            "资源用例-创建",
					"delivery_channel_name":                  "资源用例-创建",
					"delivery_channel_target_arn":            "${local.sls}",
					"configuration_item_change_notification": "true",
					"delivery_channel_type":                  "SLS",
					"oversized_data_oss_target_arn":          "${local.oss}",
					"non_compliant_notification":             "false",
					"delivery_channel_condition":             "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"1\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ACK::Cluster\\\"],\\\"multiple\\\":true}]",
					"status":                                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot":                 "true",
						"description":                            "资源用例-创建",
						"delivery_channel_name":                  "资源用例-创建",
						"configuration_item_change_notification": "true",
						"delivery_channel_type":                  "SLS",
						"non_compliant_notification":             "false",
						"delivery_channel_condition":             "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"1\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ACK::Cluster\"],\"multiple\":true}]",
						"status":                                 "0",
					}),
					slsArnCheck,
					ossArnCheck,
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"configuration_snapshot":                 "false",
					"description":                            "资源用例-编辑",
					"delivery_channel_name":                  "资源用例-编辑",
					"delivery_channel_target_arn":            "${local.sls_update}",
					"configuration_item_change_notification": "false",
					"oversized_data_oss_target_arn":          "${local.oss_update}",
					"non_compliant_notification":             "true",
					"delivery_channel_condition":             "[{\\\"filterType\\\":\\\"RuleRiskLevel\\\",\\\"value\\\":\\\"3\\\",\\\"multiple\\\":false},{\\\"filterType\\\":\\\"ResourceType\\\",\\\"values\\\":[\\\"ACS::ECS::Instance\\\"],\\\"multiple\\\":true}]",
					"status":                                 "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configuration_snapshot":                 "false",
						"description":                            "资源用例-编辑",
						"delivery_channel_name":                  "资源用例-编辑",
						"configuration_item_change_notification": "false",
						"non_compliant_notification":             "true",
						"delivery_channel_condition":             "[{\"filterType\":\"RuleRiskLevel\",\"value\":\"3\",\"multiple\":false},{\"filterType\":\"ResourceType\",\"values\":[\"ACS::ECS::Instance\"],\"multiple\":true}]",
						"status":                                 "1",
					}),
					slsUpdateArnCheck,
					ossUpdateArnCheck,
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

// Test Config Delivery. <<< Resource test cases, automatically generated.
