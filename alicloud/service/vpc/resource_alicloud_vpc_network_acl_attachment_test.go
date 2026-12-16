package vpc_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudVpcNetworkAclAttachment_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_network_acl_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, resourceAlicloudVpcNetworkAclAttachmentMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcNetworkAclAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccVpcNetworkAclAttachment-name%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceAlicloudVpcNetworkAclAttachmentBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_acl_id": "${alicloud_network_acl.default.id}",
					"resource_id":    "${alicloud_vswitch.default.id}",
					"resource_type":  "VSwitch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_acl_id": acctest.CHECKSET,
						"resource_id":    acctest.CHECKSET,
						"resource_type":  "VSwitch",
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

var resourceAlicloudVpcNetworkAclAttachmentMap = map[string]string{
	"status": acctest.CHECKSET,
}

func resourceAlicloudVpcNetworkAclAttachmentBasicDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id     = alicloud_vpc.default.id
  		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id    = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_network_acl" "default" {
  		vpc_id = alicloud_vswitch.default.vpc_id
	}
`, name)
}

func TestAccAliCloudVpcNetworkAclAttachment_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_network_acl_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, resourceAlicloudVpcNetworkAclAttachmentMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcNetworkAclAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccVpcNetworkAclAttachment-name%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceAlicloudVpcNetworkAclAttachmentBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_acl_id": "${alicloud_network_acl.default.id}",
					"resource_id":    "${alicloud_vswitch.default.id}",
					"resource_type":  "VSwitch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_acl_id": acctest.CHECKSET,
						"resource_id":    acctest.CHECKSET,
						"resource_type":  "VSwitch",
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

var resourceAlicloudVpcNetworkAclAttachmentMap1 = map[string]string{
	"status": acctest.CHECKSET,
}

func resourceAlicloudVpcNetworkAclAttachmentBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id     = alicloud_vpc.default.id
  		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id    = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_vswitch" "default1" {
  		vpc_id     = alicloud_vpc.default.id
  		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 3)
  		zone_id    = data.alicloud_zones.default.zones.1.id
	}

	resource "alicloud_network_acl" "default" {
  		vpc_id = alicloud_vswitch.default.vpc_id
	}

	resource "alicloud_vpc_network_acl_attachment" "default1" {
	  network_acl_id = alicloud_network_acl.default.id
	  resource_id    = alicloud_vswitch.default1.id
	  resource_type  = "VSwitch"
	}
`, name)
}

func TestAccAliCloudVpcNetworkAclAttachment_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_network_acl_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, resourceAlicloudVpcNetworkAclAttachmentMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcNetworkAclAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccVpcNetworkAclAttachment-name%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceAlicloudVpcNetworkAclAttachmentBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"network_acl_id": "${alicloud_network_acl.default.id}",
					"resource_id":    "${alicloud_vswitch.default.id}",
					"resource_type":  "VSwitch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_acl_id": acctest.CHECKSET,
						"resource_id":    acctest.CHECKSET,
						"resource_type":  "VSwitch",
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

var resourceAlicloudVpcNetworkAclAttachmentMap2 = map[string]string{
	"status": acctest.CHECKSET,
}

func resourceAlicloudVpcNetworkAclAttachmentBasicDependence2(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id     = alicloud_vpc.default.id
  		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  		zone_id    = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_vswitch" "default1" {
		count      = 22
  		vpc_id     = alicloud_vpc.default.id
  		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, count.index+2)
  		zone_id    = data.alicloud_zones.default.zones.1.id
	}

	resource "alicloud_network_acl" "default" {
  		vpc_id = alicloud_vswitch.default.vpc_id
	}

	resource "alicloud_vpc_network_acl_attachment" "default1" {
      count			 = 22
	  network_acl_id = alicloud_network_acl.default.id
	  resource_id    = alicloud_vswitch.default1[count.index].id
	  resource_type  = "VSwitch"
	}
`, name)
}

func TestUnitAlicloudVpcNetworkAclAttachment(t *testing.T) {
	p := Provider().ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_vpc_network_acl_attachment"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_vpc_network_acl_attachment"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"network_acl_id": "CreateVpcNetworkAclAttachmentValue",
		"resource_id":    "CreateVpcNetworkAclAttachmentValue",
		"resource_type":  "CreateVpcNetworkAclAttachmentValue",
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
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// DescribeNetworkAcls
		"NetworkAcls": map[string]interface{}{
			"NetworkAcl": []interface{}{
				map[string]interface{}{
					"NetworkAclId": "CreateVpcNetworkAclAttachmentValue",
					"Resources": map[string]interface{}{
						"Resource": []interface{}{
							map[string]interface{}{
								"ResourceId":   "CreateVpcNetworkAclAttachmentValue",
								"ResourceType": "CreateVpcNetworkAclAttachmentValue",
								"Status":       "BINDED",
							},
						},
					},
				},
			},
		},
	}
	CreateMockResponse := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_vpc_network_acl_attachment", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewVpcClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAliCloudVpcNetworkAclAttachmentCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "AssociateNetworkAcl" {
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
		err := resourceAliCloudVpcNetworkAclAttachmentCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_vpc_network_acl_attachment"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	attributesDiff := map[string]interface{}{}
	diff, err := newInstanceDiff("alicloud_vpc_network_acl_attachment", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_vpc_network_acl_attachment"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeNetworkAcls" {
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
		err := resourceAliCloudVpcNetworkAclAttachmentRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewVpcClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAliCloudVpcNetworkAclAttachmentDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_vpc_network_acl_attachment", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_vpc_network_acl_attachment"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UnassociateNetworkAcl" {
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
		err := resourceAliCloudVpcNetworkAclAttachmentDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}
