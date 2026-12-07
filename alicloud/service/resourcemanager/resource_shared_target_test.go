package resourcemanager_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/resourcemanager"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// lintignore: R001
func TestUnitAliCloudResourceManagerSharedTarget(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"resource_share_id": "AssociateResourceShareValue",
		"target_id":         "AssociateResourceShareValue",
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
	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// ListResourceShareAssociations
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId":   "AssociateResourceShareValue",
				"EntityId":          "AssociateResourceShareValue",
				"AssociationStatus": "Associated",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// AssociateResourceShare
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId": "AssociateResourceShareValue",
				"EntityId":        "AssociateResourceShareValue",
			},
		},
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_resource_manager_shared_target", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewRessharingClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourcemanager.ResourceSharedTargetCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// ListResourceShareAssociations Response
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId": "AssociateResourceShareValue",
				"EntityId":        "AssociateResourceShareValue",
			},
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "AssociateResourceShare" {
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
		err := resourcemanager.ResourceSharedTargetCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	attributesDiff := map[string]interface{}{}
	diff, err := acctest.NewInstanceDiff("alicloud_resource_manager_shared_target", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ListResourceShareAssociations" {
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
		err := resourcemanager.ResourceSharedTargetRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewRessharingClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourcemanager.ResourceSharedTargetDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_resource_manager_shared_target", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DisassociateResourceShare" {
				switch errorCode {
				case "NonRetryableError", "EntityNotExist.Role":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"ResourceShareAssociations": []interface{}{
								map[string]interface{}{
									"EntityId":          "AssociateResourceShareValue",
									"AssociationStatus": "Disassociated",
								},
							},
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourcemanager.ResourceSharedTargetDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}

}

// Test ResourceManager SharedTarget. >>> Resource test cases, automatically generated.
// Case ResourceManager下SharedTarget测试用例_20240820 7561
func TestAccAliCloudResourceManagerSharedTarget_basic7561(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_shared_target.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerSharedTargetMap7561)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourceManagerServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeResourceManagerSharedTarget")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccresourcemanager%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerSharedTargetBasicDependence7561)
	// Disassociate + re-associate would produce a new association with a new
	// create_time, so an unchanged create_time across the wait_for_association
	// toggle steps proves that the toggle stayed an in-place update.
	createTime := ""
	waitToggleKeepsCreateTime := resource.TestCheckResourceAttrWith(resourceId, "create_time", func(value string) error {
		if createTime == "" {
			createTime = value
			return nil
		}
		if createTime != value {
			return fmt.Errorf("the wait_for_association toggle replaced the association: create_time changed from %s to %s", createTime, value)
		}
		return nil
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id": "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":         "${alicloud_resource_manager_folder.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_share_id": acctest.CHECKSET,
						"target_id":         acctest.CHECKSET,
					}),
					waitToggleKeepsCreateTime,
				),
			},
			// Toggling wait_for_association to an explicit false must be an
			// in-place update: the apply runs the update instead of a
			// replacement and the association keeps its create_time.
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            "${alicloud_resource_manager_folder.default.id}",
					"wait_for_association": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					waitToggleKeepsCreateTime,
				),
			},
			// Flipping the flag back to an explicit true is the reverse toggle:
			// still in-place, still the same association. The explicit value also
			// matches the value the Read seeds on import, so the import step can
			// verify every attribute; an omitted flag would leave the false from
			// the previous step in place, because the SDK diff does not turn a
			// present state value into the default when the config omits the key.
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            "${alicloud_resource_manager_folder.default.id}",
					"wait_for_association": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					waitToggleKeepsCreateTime,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			// Re-configuring the imported association with
			// wait_for_association = false must stay an in-place update instead
			// of a replacement, and the post-apply plan must be empty (the
			// apply fails on a non-empty plan).
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            "${alicloud_resource_manager_folder.default.id}",
					"wait_for_association": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					waitToggleKeepsCreateTime,
				),
			},
		},
	})
}

var AliCloudResourceManagerSharedTargetMap7561 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudResourceManagerSharedTargetBasicDependence7561(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_resource_manager_folder" "default" {
  folder_name = var.name
}

resource "alicloud_resource_manager_resource_share" "default" {
  resource_share_name = var.name
}


`, name)
}

// Test ResourceManager SharedTarget. <<< Resource test cases, automatically generated.

// testSharedTargetUnitClient builds an AliyunClient that reaches the legacy
// RPC transport with fake static credentials, so the unit tests below run in
// every environment instead of skipping where ALICLOUD_ACCESS_KEY is unset.
// The client itself stays offline: the endpoint cache is seeded under the key
// loadApiEndpoint uses for ResourceSharing (strings.ToLower(
// ConvertKebabToSnake("ResourceSharing")) = "resourcesharing"), the preset
// AccountType skips the account type probe that NewClient would otherwise
// make, the nil SignVersion keeps the V4 branch off, and the static access
// key resolves locally. The first request would still fail loudly if the
// DoRequest patch were bypassed: it would hit the fake credentials against
// the real endpoint instead of returning the mock.
func testSharedTargetUnitClient(t *testing.T) *connectivity.AliyunClient {
	t.Helper()
	endpoints := new(sync.Map)
	endpoints.Store("resourcesharing", "resourcesharing.aliyuncs.com")
	conf := connectivity.Config{
		Region:               "cn-hangzhou",
		RegionId:             "cn-hangzhou",
		AccessKey:            "fake-unit-test-access-key-id",
		SecretKey:            "fake-unit-test-access-key-secret",
		Protocol:             "HTTPS",
		Endpoints:            endpoints,
		AccountType:          "Domestic",
		ClientReadTimeout:    30000,
		ClientConnectTimeout: 60000,
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(conf.AccessKey).
		SetAccessKeySecret(conf.SecretKey))
	if err != nil {
		t.Fatalf("failed to build the fake static credential: %s", err)
	}
	conf.Credential = credential
	rawClient, err := connectivity.NewClient(&conf)
	if err != nil {
		t.Fatalf("failed to build the unit test client: %s", err)
	}
	return rawClient
}

// The association of a target outside the resource directory stays
// Associating until the receiver accepts the resource share invitation, so
// wait_for_association = false must return from the create as soon as the
// invitation is generated, without waiting for the Associated status.

// lintignore: R001
func TestUnitAliCloudResourceManagerSharedTargetNoWait(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"resource_share_id":    "AssociateResourceShareValue",
		"target_id":            "AssociateResourceShareValue",
		"wait_for_association": false,
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	rawClient := testSharedTargetUnitClient(t)

	ReadMockResponse := map[string]interface{}{
		// ListResourceShareAssociations: the cross-account association stays
		// Associating before the receiver accepts the invitation.
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId":   "AssociateResourceShareValue",
				"EntityId":          "AssociateResourceShareValue",
				"AssociationStatus": "Associating",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// AssociateResourceShare: the invitation is generated.
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId": "AssociateResourceShareValue",
				"EntityId":        "AssociateResourceShareValue",
			},
		},
	}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		if *action == "AssociateResourceShare" {
			return CreateMockResponse, nil
		}
		return ReadMockResponse, nil
	})
	err := resourcemanager.ResourceSharedTargetCreate(dInit, rawClient)
	patches.Reset()
	assert.Nil(t, err)
	assert.Equal(t, "AssociateResourceShareValue:AssociateResourceShareValue", dInit.Id())
	assert.Equal(t, "Associating", dInit.Get("status"))
}

// The wait path surfaces a Failed association through the StateRefreshFunc
// fail states; when the wait is disabled that machinery is skipped, so the
// create must still fail on a Failed status read back after the create call
// instead of succeeding with the failure silently recorded in the state.

// lintignore: R001
func TestUnitAliCloudResourceManagerSharedTargetNoWaitFailedStatus(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"resource_share_id":    "AssociateResourceShareValue",
		"target_id":            "AssociateResourceShareValue",
		"wait_for_association": false,
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	rawClient := testSharedTargetUnitClient(t)

	ReadMockResponse := map[string]interface{}{
		// ListResourceShareAssociations: the association reached the failure
		// terminal state without the create call returning an error.
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId":   "AssociateResourceShareValue",
				"EntityId":          "AssociateResourceShareValue",
				"AssociationStatus": "Failed",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// AssociateResourceShare: the invitation is generated and the call
		// itself succeeds.
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId": "AssociateResourceShareValue",
				"EntityId":        "AssociateResourceShareValue",
			},
		},
	}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		if *action == "AssociateResourceShare" {
			return CreateMockResponse, nil
		}
		return ReadMockResponse, nil
	})
	err := resourcemanager.ResourceSharedTargetCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "Failed")
	// The id was set from the create response before the status check failed,
	// so the error names the exact association it rejected.
	assert.Equal(t, "AssociateResourceShareValue:AssociateResourceShareValue", dInit.Id())
}

// A shared target of an account outside the resource directory must be
// creatable with wait_for_association = false: the sharing side runs as the
// account of ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1, and the receiver account of
// ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 only contributes its account ID as the
// target. The two numbered accounts must be same-site and distinct, otherwise
// the association is rejected with InvalidTarget.SiteMismatch.
func TestAccAliCloudResourceManagerSharedTarget_crossAccount(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_shared_target.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerSharedTargetCrossAccountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourceManagerServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeResourceManagerSharedTarget")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccresourcemanager%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerSharedTargetCrossAccountDependence)

	if os.Getenv("ALICLOUD_ACCESS_KEY_1") == "" || os.Getenv("ALICLOUD_SECRET_KEY_1") == "" || os.Getenv("ALICLOUD_ACCESS_KEY_2") == "" || os.Getenv("ALICLOUD_SECRET_KEY_2") == "" {
		t.Skipf("Skipping: set ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 and ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 for the same-site owner and receiver accounts")
	}
	ownerAccountId := testAccResourceManagerSharedTargetOwnerAccountId(t)
	receiverAccountId := testAccResolveResourceManagerHandshakeInvitedAccountId(t)
	if ownerAccountId == receiverAccountId {
		t.Fatalf("the cross-account shared target requires ALICLOUD_ACCESS_KEY_1 and ALICLOUD_ACCESS_KEY_2 to belong to different accounts, both resolve to %s", ownerAccountId)
	}

	// Disassociate + re-associate would produce a new association with a
	// new create_time, so an unchanged create_time across the
	// wait_for_association toggle steps proves that the toggle stayed an
	// in-place update.
	createTime := ""
	waitToggleKeepsCreateTime := resource.TestCheckResourceAttrWith(resourceId, "create_time", func(value string) error {
		if createTime == "" {
			createTime = value
			return nil
		}
		if createTime != value {
			return fmt.Errorf("the wait_for_association toggle replaced the association: create_time changed from %s to %s", createTime, value)
		}
		return nil
	})
	waitToggleCheck := resource.ComposeTestCheckFunc(
		testAccCheck(map[string]string{
			"resource_share_id": acctest.CHECKSET,
			"target_id":         receiverAccountId,
			// The receiver has not accepted the invitation, so the
			// association stays Associating and the create returns
			// without waiting for it.
			"status": "Associating",
		}),
		waitToggleKeepsCreateTime,
	)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// No region pin: the cross-account pair under test
			// (ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 with
			// ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2) is an international pair,
			// so the runner region flows through to the raw OpenAPI clients
			// and the configured providers unchanged.
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The disassociated association record is cleaned up by the service
		// asynchronously: accept NotFound and Disassociated alike.
		CheckDestroy: func(s *terraform.State) error {
			return retry.Retry(5*time.Minute, func() *retry.RetryError {
				for _, rs := range s.RootModule().Resources {
					if rs.Type != "alicloud_resource_manager_shared_target" {
						continue
					}
					object, err := resourcemanager.NewResourceManagerServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient)).DescribeResourceManagerSharedTarget(rs.Primary.ID)
					if err != nil {
						if errs.NotFoundError(err) {
							continue
						}
						return retry.NonRetryableError(err)
					}
					if status := fmt.Sprint(object["AssociationStatus"]); status != "Disassociated" {
						return retry.RetryableError(fmt.Errorf("the shared target %s is still %s", rs.Primary.ID, status))
					}
				}
				return nil
			})
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            receiverAccountId,
					"wait_for_association": "false",
				}),
				Check: waitToggleCheck,
			},
			// Flipping the flag to true on the existing cross-account target
			// is an in-place update: it must not disassociate the target and
			// re-run the (timing-out) create-time wait.
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            receiverAccountId,
					"wait_for_association": "true",
				}),
				Check: waitToggleCheck,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            receiverAccountId,
					"wait_for_association": "false",
				}),
				Check: waitToggleCheck,
			},
			// Importing the existing cross-account association and applying a
			// wait_for_association = false configuration: the read seeds the
			// default true into the imported state, so the flag flips in place
			// instead of planning a replacement, and the post-apply plan is
			// empty. ImportStateVerify ignores the flag because the prior
			// state carries the explicit false while the read seeds true.
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok {
						return "", fmt.Errorf("resource %s not found in the state", resourceId)
					}
					return rs.Primary.ID, nil
				},
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"wait_for_association"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_share_id":    "${alicloud_resource_manager_resource_share.default.id}",
					"target_id":            receiverAccountId,
					"wait_for_association": "false",
				}),
				Check: waitToggleCheck,
			},
		},
	})
}

var AliCloudResourceManagerSharedTargetCrossAccountMap = map[string]string{
	"create_time": acctest.CHECKSET,
}

// testAccResourceManagerSharedTargetOwnerAccountId derives the account id
// behind ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1, so the cross-account case can
// assert that the sharing and the receiving credentials belong to distinct
// accounts of the same site.
func testAccResourceManagerSharedTargetOwnerAccountId(t *testing.T) string {
	t.Helper()
	ak := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	sk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	region := strings.TrimSpace(os.Getenv("ALICLOUD_REGION"))
	if region == "" {
		region = "cn-hangzhou"
	}
	client, err := sdk.NewClientWithAccessKey(region, ak, sk)
	if err != nil {
		t.Fatalf("failed to build STS client for the owner account: %s", err)
	}
	result, err := testAccResourceManagerHandshakeCommonRequest(client, "Sts", "2015-04-01", "sts.aliyuncs.com", "GetCallerIdentity", nil)
	if err != nil {
		t.Fatalf("failed to derive the owner account id from ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1: %s", err)
	}
	accountId := strings.TrimSpace(fmt.Sprint(result["AccountId"]))
	if accountId == "" {
		t.Fatal("STS GetCallerIdentity returned an empty AccountId for the owner account")
	}
	return accountId
}

func AliCloudResourceManagerSharedTargetCrossAccountDependence(name string) string {
	region := strings.TrimSpace(os.Getenv("ALICLOUD_REGION"))
	if region == "" {
		region = "cn-hangzhou"
	}
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

# The sharing side runs as the account of the numbered credentials, paired
# with the receiver of ALICLOUD_ACCESS_KEY_2: both are same-site, so the
# association of the external target is not rejected for a site mismatch.
provider "alicloud" {
  region     = "%s"
  access_key = "%s"
  secret_key = "%s"
}

resource "alicloud_resource_manager_resource_share" "default" {
  resource_share_name    = var.name
  allow_external_targets = true
}

`, name, region, strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1")), strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1")))
}

// The SimpleDiff scenarios that grounded the P1 verdict: the explicit
// true -> false and false -> true toggles, and the imported (or pre-upgrade)
// state that does not carry the flag while the configuration pins it to
// false. With ForceNew removed each one must plan an in-place update, and a
// read-backfilled state against the omitted default must plan no change at
// all.
func TestUnitAliCloudResourceManagerSharedTargetWaitToggleDiff(t *testing.T) {
	r := resourcemanager.ResourceSharedTarget()
	baseState := func() *sdkterraform.InstanceState {
		return &sdkterraform.InstanceState{
			ID: "AssociateResourceShareValue:AssociateResourceShareValue",
			Attributes: map[string]string{
				"id":                "AssociateResourceShareValue:AssociateResourceShareValue",
				"resource_share_id": "AssociateResourceShareValue",
				"target_id":         "AssociateResourceShareValue",
				"status":            "Associated",
				"create_time":       "2026-12-01T00:00:00Z",
			},
		}
	}
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"resource_share_id": "AssociateResourceShareValue",
			"target_id":         "AssociateResourceShareValue",
		}
	}
	cases := []struct {
		name        string
		stateValue  string
		configValue interface{}
		expectDiff  bool
	}{
		{"explicit true to false", "true", false, true},
		{"explicit false to true", "false", true, true},
		{"state without the flag to false", "", false, true},
		{"read-backfilled state to the omitted default", "true", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := baseState()
			if c.stateValue != "" {
				state.Attributes["wait_for_association"] = c.stateValue
			}
			raw := baseConfig()
			if c.configValue != nil {
				raw["wait_for_association"] = c.configValue
			}
			diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(raw), nil)
			if err != nil {
				t.Fatalf("diff error: %s", err)
			}
			if diff == nil {
				if c.expectDiff {
					t.Fatalf("expected a wait_for_association diff, got no diff at all")
				}
				return
			}
			attrDiff, ok := diff.Attributes["wait_for_association"]
			if !ok {
				if c.expectDiff {
					t.Fatalf("expected a wait_for_association diff, got none (attributes: %v)", diff.Attributes)
				}
				return
			}
			if !c.expectDiff {
				t.Fatalf("expected no wait_for_association diff, got %#v", attrDiff)
			}
			if attrDiff.RequiresNew {
				t.Fatalf("%s must plan an in-place update, not a replacement", c.name)
			}
			if diff.RequiresNew() {
				t.Fatalf("%s: the whole plan must not require a replacement (attributes: %v)", c.name, diff.Attributes)
			}
		})
	}
}

// Flipping wait_for_association must never reach the cloud association API:
// the update issues only the ListResourceShareAssociations read — neither
// AssociateResourceShare nor DisassociateResourceShare — so the association
// id and the receiver permissions survive the toggle. The read also seeds
// the default into a state that does not carry the flag yet, which is the
// imported state shape.
func TestUnitAliCloudResourceManagerSharedTargetUpdate(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	rawClient := testSharedTargetUnitClient(t)
	ReadMockResponse := map[string]interface{}{
		// ListResourceShareAssociations
		"ResourceShareAssociations": []interface{}{
			map[string]interface{}{
				"ResourceShareId":   "AssociateResourceShareValue",
				"EntityId":          "AssociateResourceShareValue",
				"AssociationStatus": "Associated",
				"CreateTime":        "2026-12-01T00:00:00Z",
			},
		},
	}
	actions := make([]string, 0)
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		actions = append(actions, *action)
		return ReadMockResponse, nil
	})
	defer patches.Reset()

	// The toggled shape: the state carries the explicit false from a config
	// that just flipped the flag.
	state := &sdkterraform.InstanceState{
		ID: "AssociateResourceShareValue:AssociateResourceShareValue",
		Attributes: map[string]string{
			"id":                   "AssociateResourceShareValue:AssociateResourceShareValue",
			"resource_share_id":    "AssociateResourceShareValue",
			"target_id":            "AssociateResourceShareValue",
			"status":               "Associated",
			"create_time":          "2026-12-01T00:00:00Z",
			"wait_for_association": "true",
		},
	}
	dExisted, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(state, nil)
	assert.Nil(t, dExisted.Set("wait_for_association", false))
	err := resourcemanager.ResourceSharedTargetUpdate(dExisted, rawClient)
	assert.Nil(t, err)
	assert.Equal(t, "AssociateResourceShareValue:AssociateResourceShareValue", dExisted.Id())
	// The applied flag survives the update instead of being reset.
	assert.Equal(t, false, dExisted.Get("wait_for_association"))
	// Only the read ran: the toggle must not associate or disassociate.
	assert.Equal(t, []string{"ListResourceShareAssociations"}, actions)

	// The imported shape: the state does not carry the flag, so the update's
	// read seeds the default true.
	importedState := &sdkterraform.InstanceState{
		ID: "AssociateResourceShareValue:AssociateResourceShareValue",
		Attributes: map[string]string{
			"id":                "AssociateResourceShareValue:AssociateResourceShareValue",
			"resource_share_id": "AssociateResourceShareValue",
			"target_id":         "AssociateResourceShareValue",
			"status":            "Associated",
			"create_time":       "2026-12-01T00:00:00Z",
		},
	}
	dImported, _ := schema.InternalMap(p["alicloud_resource_manager_shared_target"].Schema).Data(importedState, nil)
	err = resourcemanager.ResourceSharedTargetUpdate(dImported, rawClient)
	assert.Nil(t, err)
	waited, exists := dImported.GetOkExists("wait_for_association")
	assert.True(t, exists, "the read must seed the default into the imported state")
	assert.Equal(t, true, waited)
}
