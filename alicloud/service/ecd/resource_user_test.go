package ecd_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strconv"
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
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecd"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	tfstate "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_ecd_user",
		&resource.Sweeper{
			Name: "alicloud_ecd_user",
			F:    testSweepEcdUser,
		})
}

func testSweepEcdUser(region string) error {
	rawClient, err := ecdTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	action := "DescribeUsers"
	request := map[string]interface{}{}

	request["MaxResults"] = helper.PageSizeLarge

	var response map[string]interface{}

	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(2*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("eds-user", "2021-03-08", action, nil, request, true)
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
		resp, err := jsonpath.Get("$.Users", response)
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["EndUserId"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping User: %s", item["EndUserId"].(string))
				continue
			}
			action := "RemoveUsers"
			request := map[string]interface{}{
				"Users": []string{item["EndUserId"].(string)},
			}
			_, err = client.RpcPost("eds-user", "2021-03-08", action, nil, request, true)
			if err != nil {
				log.Printf("[ERROR] Failed to delete User (%s): %s", item["EndUserId"].(string), err)
			}
			log.Printf("[INFO] Delete User success: %s ", item["EndUserId"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudECDUser_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecd_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudECDUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecd.NewEdsUserService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcdUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccecduser%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudECDUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"end_user_id": name,
					"email":       "hello.uuu@aaa.com",
					"phone":       fmt.Sprintf("158016%d", rand),
					"password":    fmt.Sprintf("%d", rand),
					"status":      "Unlocked",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"end_user_id": name,
						"email":       "hello.uuu@aaa.com",
						"phone":       fmt.Sprintf("158016%d", rand),
						"password":    fmt.Sprintf("%d", rand),
						"status":      acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Locked",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"business_channel", "password"},
			},
		},
	})
}

var AlicloudECDUserMap0 = map[string]string{
	"status":      acctest.CHECKSET,
	"end_user_id": acctest.CHECKSET,
}

func AlicloudECDUserBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
`, name)
}

func TestUnitAlicloudECDUser(t *testing.T) {
	p := ecd.ResourceUser()
	d, _ := schema.InternalMap(p.Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p.Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"end_user_id": "MockEndUserId",
		"email":       "hello.uuu@aaa.com",
		"phone":       "phone",
		"password":    "password",
		"status":      "Unlocked",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := ecdTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Users": []interface{}{
			map[string]interface{}{
				"EndUserId":          "MockEndUserId",
				"Email":              "email",
				"Phone":              "phone",
				"Status":             0,
				"OwnerType":          "Normal",
				"OrgId":              "org-mock",
				"RealNickName":       "nick-mock",
				"Remark":             "remark-mock",
				"PasswordExpireDays": 90,
				"Groups": []interface{}{
					map[string]interface{}{"GroupId": "ug-mock"},
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       ecdString(errorCode),
				Data:       ecdString(errorCode),
				Message:    ecdString(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecd_user", "MockEndUserId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       ecdString(errorCode),
				Data:       ecdString(errorCode),
				Message:    ecdString(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["EndUserId"] = "MockEndUserId"
			return result, nil
		},
		"CreateExistedUser": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["EndUserId"] = "MockEndUserId"
			result["CreateResult"] = map[string]interface{}{
				"FailedUsers": []interface{}{
					map[string]interface{}{
						"EndUserId":    "MockEndUserId",
						"ErrorCode":    "ExistedEndUserId",
						"ErrorMessage": "the user already exists",
					},
				},
			}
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
		"UserStatus": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"Users": []interface{}{
					map[string]interface{}{
						"EndUserId": "MockEndUserId",
						"Email":     "email",
						"Phone":     "phone",
						"Status":    9,
					},
				},
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEdsuserClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       ecdString("loadEndpoint error"),
				Data:       ecdString("loadEndpoint error"),
				Message:    ecdString("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := ecd.ResourceUser().Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := ecd.ResourceUser().Create(d, rawClient)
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
		describeCalls := 0
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			describeCalls++
			if describeCalls == 1 {
				return nil, errs.NotFoundErr("ECD", "MockEndUserId")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Create(dCreate, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.Nil(t, err)
	})

	t.Run("CreateRetryError", func(t *testing.T) {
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
		err := ecd.ResourceUser().Create(dCreate, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("CreateExistedUserReturnsImportError", func(t *testing.T) {
		dCreate2, _ := schema.InternalMap(p.Schema).Data(nil, nil)
		dCreate2.MarkNewResource()
		for key, value := range map[string]interface{}{
			"end_user_id": "MockEndUserId",
			"email":       "hello.uuu@aaa.com",
			"phone":       "phone",
			"password":    "password",
			"status":      "Unlocked",
		} {
			assert.Nil(t, dCreate2.Set(key, value))
		}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["CreateExistedUser"]("")
		})
		err := ecd.ResourceUser().Create(dCreate2, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		if err != nil {
			assert.Contains(t, err.Error(), "ExistedEndUserId")
			assert.Contains(t, err.Error(), "terraform import alicloud_ecd_user")
		}
		assert.Equal(t, "", dCreate2.Id())
	})

	t.Run("ReadClearsMissingOptionalFields", func(t *testing.T) {
		resourceData1, _ := schema.InternalMap(p.Schema).Data(nil, nil)
		resourceData1.SetId("MockEndUserId")
		assert.Nil(t, resourceData1.Set("owner_type", "Normal"))
		assert.Nil(t, resourceData1.Set("org_id", "org-mock"))
		assert.Nil(t, resourceData1.Set("real_nick_name", "nick-mock"))
		assert.Nil(t, resourceData1.Set("remark", "remark-mock"))
		assert.Nil(t, resourceData1.Set("password_expire_days", 90))
		patcheDescribeEcdUserRead := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUser", func(*ecd.EdsUserService, string, ...string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"EndUserId": "MockEndUserId",
				"Email":     "email",
				"Phone":     "phone",
				"Status":    0,
			}, nil
		})
		err := ecd.ResourceUser().Read(resourceData1, rawClient)
		patcheDescribeEcdUserRead.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "", resourceData1.Get("owner_type"))
		assert.Equal(t, "", resourceData1.Get("org_id"))
		assert.Equal(t, "", resourceData1.Get("real_nick_name"))
		assert.Equal(t, "", resourceData1.Get("remark"))
		assert.Equal(t, 0, resourceData1.Get("password_expire_days"))
	})

	// Set ID for Update and Delete Method
	d.SetId("MockEndUserId")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       ecdString("loadEndpoint error"),
				Data:       ecdString("loadEndpoint error"),
				Message:    ecdString("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := ecd.ResourceUser().Update(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateUnlockUsersAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["NotFoundError"]("ResourceNotfound")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateUnlockUsersNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Unlocked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateUnlockUsersRetryError", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Unlocked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateLockUsersNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Locked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UserStatus"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateLockUsersRetryError", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Locked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UserStatus"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateUnlockUsersAbNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Unlocked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateLockUsersAbNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Locked"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UserStatus"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateStatusNoopSkipsWrite", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			oldStatus   string
			target      string
			describeKey string
		}{
			{name: "LockedAlready", oldStatus: "Unlocked", target: "Locked", describeKey: "UserStatus"},
			{name: "UnlockedAlready", oldStatus: "Locked", target: "Unlocked", describeKey: "UpdateNormal"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				diff := terraform.NewInstanceDiff()
				diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: tc.oldStatus, New: tc.target}
				resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
				resourceData1.SetId(d.Id())
				callCount := 0
				patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
					callCount++
					return responseMock["UpdateNormal"]("")
				})
				patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
					return responseMock[tc.describeKey]("")
				})
				err := ecd.ResourceUser().Update(resourceData1, rawClient)
				patches.Reset()
				patcheDescribeEcdUser.Reset()
				assert.Nil(t, err)
				assert.Equal(t, 0, callCount, "no write request should be sent when remote status already matches target")
			})
		}
	})

	t.Run("UpdateAutoLockTimeLockedRejected", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["auto_lock_time"] = &terraform.ResourceAttrDiff{Old: "2035-01-01 00:00:00", New: "2036-01-01"}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		_ = resourceData1.Set("status", "Locked")
		callCount := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			callCount++
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UserStatus"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.NotNil(t, err)
		assert.Equal(t, 0, callCount, "changing auto_lock_time on a locked account must not issue any write")
	})

	t.Run("UpdateAutoLockTimeUnlockedOnlyUnlocks", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["auto_lock_time"] = &terraform.ResourceAttrDiff{Old: "2035-01-01 00:00:00", New: "2036-01-01"}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		_ = resourceData1.Set("status", "Unlocked")
		callCount := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			callCount++
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 1, callCount, "an unlocked account should only receive the UnlockUsers call carrying AutoLockTime")
	})

	t.Run("UpdateAutoLockTimeUnlockedThenLocked", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["auto_lock_time"] = &terraform.ResourceAttrDiff{Old: "2035-01-01 00:00:00", New: "2036-01-01"}
		diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: "Unlocked", New: "Locked"}
		resourceData1 := ecdUserUnitDataWithRawConfig(p, diff)
		resourceData1.SetId(d.Id())
		callCount := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			callCount++
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeEcdUser := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := ecd.ResourceUser().Update(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeEcdUser.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 2, callCount, "an unlocked account changing status to Locked with auto_lock_time should unlock with AutoLockTime then lock")
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEdsuserClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       ecdString("loadEndpoint error"),
				Data:       ecdString("loadEndpoint error"),
				Message:    ecdString("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := ecd.ResourceUser().Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Forbidden")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := ecd.ResourceUser().Delete(d, rawClient)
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
		err := ecd.ResourceUser().Delete(d, rawClient)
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
		err := ecd.ResourceUser().Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteRetryableError", func(t *testing.T) {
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
			return responseMock["DeleteNormal"]("")
		})
		err := ecd.ResourceUser().Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeEcdUserNotFound", func(t *testing.T) {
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
		err := ecd.ResourceUser().Read(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeEcdUserAbnormal", func(t *testing.T) {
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
		err := ecd.ResourceUser().Read(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitAlicloudECDUserLogoutSessionRequestSemantics(t *testing.T) {
	for _, tc := range []struct {
		name        string
		configured  bool
		value       bool
		wantFormVal string
	}{
		{name: "Omitted"},
		{name: "ExplicitFalse", configured: true, value: false, wantFormVal: "false"},
		{name: "ExplicitTrue", configured: true, value: true, wantFormVal: "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var locked atomic.Bool
			var lockCalls atomic.Int32
			var logoutValues []string
			var logoutPresent bool
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					status := 0
					if locked.Load() {
						status = 9
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{
							"EndUserId": "unit-user", "Email": "unit@example.com", "Status": status, "Groups": []interface{}{},
						}},
					})
				case "LockUsers":
					lockCalls.Add(1)
					logoutValues, logoutPresent = r.Form["LogoutSession"]
					locked.Store(true)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked",
			}
			if tc.configured {
				config["logout_session"] = tc.value
			}
			priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
			})
			priorData.SetId("unit-user")
			prior := priorData.State()
			diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("expected an Unlocked to Locked update")
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			_, diags := r.Apply(context.Background(), prior, diff, client)
			if diags.HasError() {
				t.Fatalf("apply: %v", diags)
			}
			if got := lockCalls.Load(); got != 1 {
				t.Fatalf("LockUsers calls = %d, want 1", got)
			}
			if !tc.configured {
				if logoutPresent {
					t.Fatalf("LogoutSession must be omitted, got %v", logoutValues)
				}
				return
			}
			if !logoutPresent || len(logoutValues) != 1 || logoutValues[0] != tc.wantFormVal {
				t.Fatalf("LogoutSession form values = %v (present=%v), want [%s]", logoutValues, logoutPresent, tc.wantFormVal)
			}
		})
	}
}

func TestUnitAlicloudECDUserLogoutSessionOnlyChangeRequiresLockedStatus(t *testing.T) {
	var writeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if r.Form.Get("Action") != "DescribeUsers" {
			writeCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
			return
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{
			"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
		})
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "logout_session": false,
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "logout_session": true,
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "requires an explicit status") {
		t.Fatalf("expected a standalone logout_session update to be rejected, got %v", diags)
	}
	if got := writeCalls.Load(); got != 0 {
		t.Fatalf("remote write calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserLogoutSessionChangeRelocksWithExplicitLockedStatus(t *testing.T) {
	var lockCalls atomic.Int32
	var unlockCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 9, "Groups": []interface{}{}}},
			})
		case "LockUsers":
			lockCalls.Add(1)
			if got := r.Form.Get("LogoutSession"); got != "true" {
				t.Errorf("LogoutSession = %q, want true", got)
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		case "UnlockUsers":
			unlockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "logout_session": false,
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "logout_session": true,
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("apply logout_session change with explicit Locked status: %v", diags)
	}
	if got := lockCalls.Load(); got != 1 {
		t.Fatalf("LockUsers calls = %d, want 1", got)
	}
	if got := unlockCalls.Load(); got != 0 {
		t.Fatalf("UnlockUsers calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserLogoutSessionRemovalOmitsRequestField(t *testing.T) {
	var lockCalls atomic.Int32
	var unlockCalls atomic.Int32
	var logoutValues []string
	var logoutPresent bool
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 9, "Groups": []interface{}{}}},
			})
		case "LockUsers":
			lockCalls.Add(1)
			logoutValues, logoutPresent = r.Form["LogoutSession"]
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		case "UnlockUsers":
			unlockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "logout_session": true,
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("apply logout_session removal with explicit Locked status: %v", diags)
	}
	if got := lockCalls.Load(); got != 1 {
		t.Fatalf("LockUsers calls = %d, want 1", got)
	}
	if got := unlockCalls.Load(); got != 0 {
		t.Fatalf("UnlockUsers calls = %d, want 0", got)
	}
	if logoutPresent {
		t.Fatalf("LogoutSession must be omitted after configured-to-removed transition, got %v", logoutValues)
	}
}

func TestUnitAlicloudECDUserAutoLockTimeRemovalRejectsBeforeRequests(t *testing.T) {
	var requestCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		requestCalls.Add(1)
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "auto_lock_time": "2035-01-01 00:00:00",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "removing auto_lock_time is not supported") {
		t.Fatalf("expected auto_lock_time removal to be rejected, got %v", diags)
	}
	if got := requestCalls.Load(); got != 0 {
		t.Fatalf("remote calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserUpdatePropagatesQuitGroupNotFound(t *testing.T) {
	var quitCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
				t.Errorf("DescribeUsers BusinessChannel = %q, want CUSTOM", got)
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "UserBatchQuitGroup":
			quitCalls.Add(1)
			if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
				t.Errorf("UserBatchQuitGroup BusinessChannel = %q, want CUSTOM", got)
			}
			w.WriteHeader(http.StatusNotFound)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "InvalidGroupId.NotFound", "Message": "group not found"})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "group_id_list": []interface{}{"group-old"}, "business_channel": "CUSTOM",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "group_id_list": []interface{}{}, "business_channel": "CUSTOM",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "InvalidGroupId.NotFound") {
		t.Fatalf("expected QuitGroup InvalidGroupId.NotFound to be propagated, got %v", diags)
	}
	if got := quitCalls.Load(); got != 1 {
		t.Fatalf("UserBatchQuitGroup calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserDeleteSendsBusinessChannel(t *testing.T) {
	var removeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if got := r.Form.Get("Action"); got != "RemoveUsers" {
			t.Errorf("unexpected action %q", got)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		removeCalls.Add(1)
		if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
			t.Errorf("BusinessChannel = %q, want CUSTOM", got)
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "business_channel": "CUSTOM",
	})
	d.SetId("unit-user")
	if err := r.Delete(d, client); err != nil {
		t.Fatalf("delete with business channel: %v", err)
	}
	if got := removeCalls.Load(); got != 1 {
		t.Fatalf("RemoveUsers calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserUpdateSharesOperationDeadline(t *testing.T) {
	var joinCalls atomic.Int32
	secondRequestCanceled := make(chan struct{})
	var cancelOnce sync.Once
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if r.Form.Get("Action") != "UserBatchJoinGroup" {
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		call := joinCalls.Add(1)
		if call == 1 {
			time.Sleep(250 * time.Millisecond)
		} else {
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(secondRequestCanceled) })
				return
			case <-time.After(2 * time.Second):
			}
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
	})
	r := ecd.ResourceUser()
	updateTimeout := 500 * time.Millisecond
	r.Timeouts = &schema.ResourceTimeout{Update: &updateTimeout}
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "group_id_list": []interface{}{},
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "group_id_list": []interface{}{"ug-a", "ug-b"},
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected a two-group update")
	}
	started := time.Now()
	_, diags := r.Apply(context.Background(), prior, diff, client)
	elapsed := time.Since(started)
	if !diags.HasError() {
		t.Fatal("expected the shared operation deadline to stop the second write")
	}
	if elapsed > 650*time.Millisecond {
		t.Fatalf("two writes took %s; the second write restarted the operation budget", elapsed)
	}
	if got := joinCalls.Load(); got != 2 {
		t.Fatalf("UserBatchJoinGroup calls = %d, want 2", got)
	}
	select {
	case <-secondRequestCanceled:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the in-flight second write was not canceled with the operation deadline")
	}
}

func TestUnitAlicloudECDUserUpdateCancelsPreflightRead(t *testing.T) {
	readCanceled := make(chan struct{})
	var cancelOnce sync.Once
	var lockCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(readCanceled) })
				return
			case <-time.After(2 * time.Second):
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
			}
		case "LockUsers":
			lockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	updateTimeout := 300 * time.Millisecond
	r.Timeouts = &schema.ResourceTimeout{Update: &updateTimeout}
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked"}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	started := time.Now()
	_, diags := r.Apply(context.Background(), prior, diff, client)
	elapsed := time.Since(started)
	if !diags.HasError() {
		t.Fatal("expected the preflight read to stop at the operation deadline")
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("preflight read exceeded the shared deadline: %s", elapsed)
	}
	if got := lockCalls.Load(); got != 0 {
		t.Fatalf("LockUsers calls = %d, want no write after a canceled preflight read", got)
	}
	select {
	case <-readCanceled:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the preflight DescribeUsers request was not canceled")
	}
}

func TestUnitAlicloudECDUserUpdateCancelsFinalRead(t *testing.T) {
	finalReadCanceled := make(chan struct{})
	var cancelOnce sync.Once
	var describeCalls atomic.Int32
	var lockCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			call := describeCalls.Add(1)
			if call == 1 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{
					"Users": []interface{}{map[string]interface{}{
						"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{},
					}},
				})
				return
			}
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(finalReadCanceled) })
				return
			case <-time.After(2 * time.Second):
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
			}
		case "LockUsers":
			lockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	updateTimeout := 500 * time.Millisecond
	r.Timeouts = &schema.ResourceTimeout{Update: &updateTimeout}
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked"}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	started := time.Now()
	_, diags := r.Apply(context.Background(), prior, diff, client)
	elapsed := time.Since(started)
	if !diags.HasError() {
		t.Fatal("expected the final read to stop at the operation deadline")
	}
	if elapsed > 700*time.Millisecond {
		t.Fatalf("final read exceeded the shared deadline: %s", elapsed)
	}
	if got := lockCalls.Load(); got != 1 {
		t.Fatalf("LockUsers calls = %d, want 1", got)
	}
	if got := describeCalls.Load(); got != 2 {
		t.Fatalf("DescribeUsers calls = %d, want preflight and final reads", got)
	}
	select {
	case <-finalReadCanceled:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the final DescribeUsers request was not canceled")
	}
}

func TestUnitAlicloudECDUserCreateRejectsLogoutSessionWithoutLockedStatus(t *testing.T) {
	var requestCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		requestCalls.Add(1)
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
	})
	r := ecd.ResourceUser()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "logout_session": true,
	}
	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
	d.MarkNewResource()
	err = r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "configuring logout_session requires an explicit status") {
		t.Fatalf("expected invalid Create logout_session configuration to be rejected, got %v", err)
	}
	if got := requestCalls.Load(); got != 0 {
		t.Fatalf("remote calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserCreateSendsLogoutSessionWhenAlreadyLocked(t *testing.T) {
	for _, value := range []bool{false, true} {
		t.Run(fmt.Sprintf("LogoutSession_%t", value), func(t *testing.T) {
			var createCalls atomic.Int32
			var lockCalls atomic.Int32
			var unlockCalls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
						t.Errorf("DescribeUsers BusinessChannel = %q, want CUSTOM", got)
					}
					if createCalls.Load() == 0 {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 9, "Groups": []interface{}{}}},
					})
				case "CreateUsers":
					createCalls.Add(1)
					if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
						t.Errorf("BusinessChannel = %q, want CUSTOM", got)
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				case "LockUsers":
					lockCalls.Add(1)
					if got := r.Form.Get("LogoutSession"); got != strconv.FormatBool(value) {
						t.Errorf("LogoutSession = %q, want %t", got, value)
					}
					if got := r.Form.Get("BusinessChannel"); got != "CUSTOM" {
						t.Errorf("BusinessChannel = %q, want CUSTOM", got)
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				case "UnlockUsers":
					unlockCalls.Add(1)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "logout_session": value, "business_channel": "CUSTOM",
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
			d.MarkNewResource()
			if err := r.Create(d, client); err != nil {
				t.Fatalf("create with explicit Locked and LogoutSession=%t: %v", value, err)
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want 1", got)
			}
			if got := lockCalls.Load(); got != 1 {
				t.Fatalf("LockUsers calls = %d, want 1", got)
			}
			if got := unlockCalls.Load(); got != 0 {
				t.Fatalf("UnlockUsers calls = %d, want 0", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserBusinessChannelStandaloneUpdateAndRemoval(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		status                     string
		oldChannel                 string
		newChannel                 string
		remove                     bool
		wantAction                 string
		wantBusinessChannel        string
		wantBusinessChannelPresent bool
	}{
		{name: "unlocked custom update", status: "Unlocked", oldChannel: "ENTERPRISE", newChannel: "CUSTOM", wantAction: "UnlockUsers", wantBusinessChannel: "CUSTOM", wantBusinessChannelPresent: true},
		{name: "locked custom update", status: "Locked", oldChannel: "ENTERPRISE", newChannel: "CUSTOM", wantAction: "LockUsers", wantBusinessChannel: "CUSTOM", wantBusinessChannelPresent: true},
		{name: "unlocked removal", status: "Unlocked", oldChannel: "CUSTOM", remove: true, wantAction: "UnlockUsers"},
		{name: "locked removal", status: "Locked", oldChannel: "CUSTOM", remove: true, wantAction: "LockUsers"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writeCalls atomic.Int32
			var gotBusinessChannel string
			var gotBusinessChannelPresent bool
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					values, present := r.Form["BusinessChannel"]
					if present != !tc.remove {
						t.Errorf("DescribeUsers BusinessChannel presence = %t, want %t", present, !tc.remove)
					}
					if !tc.remove && (len(values) != 1 || values[0] != tc.newChannel) {
						t.Errorf("DescribeUsers BusinessChannel = %v, want [%s]", values, tc.newChannel)
					}
					status := 0
					if tc.status == "Locked" {
						status = 9
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": status, "Groups": []interface{}{}}},
					})
				case tc.wantAction:
					writeCalls.Add(1)
					values, present := r.Form["BusinessChannel"]
					gotBusinessChannelPresent = present
					if present && len(values) > 0 {
						gotBusinessChannel = values[0]
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": tc.status, "business_channel": tc.oldChannel,
			})
			priorData.SetId("unit-user")
			prior := priorData.State()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": tc.status,
			}
			if !tc.remove {
				config["business_channel"] = tc.newChannel
			}
			diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			newState, diags := r.Apply(context.Background(), prior, diff, client)
			if diags.HasError() {
				t.Fatalf("business channel update failed: %v", diags)
			}
			if tc.remove {
				if got, ok := newState.Attributes["business_channel"]; !ok || got != "" {
					t.Fatalf("business_channel state = %q (present=%t) after removal, want present empty value", got, ok)
				}
			} else if got := newState.Attributes["business_channel"]; got != tc.newChannel {
				t.Fatalf("business_channel state = %q, want %q", got, tc.newChannel)
			}
			if !tc.remove {
				refreshData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
					"end_user_id": "unit-user", "email": "unit@example.com", "status": tc.status, "business_channel": tc.newChannel,
				})
				refreshData.SetId("unit-user")
				if err := r.Read(refreshData, client); err != nil {
					t.Fatalf("ordinary refresh with configured business channel: %v", err)
				}
				if got := refreshData.Get("business_channel"); got != tc.newChannel {
					t.Fatalf("ordinary refresh changed configured business_channel to %q, want %q", got, tc.newChannel)
				}
			}
			if got := writeCalls.Load(); got != 1 {
				t.Fatalf("%s calls = %d, want one standalone business-channel update", tc.wantAction, got)
			}
			if gotBusinessChannelPresent != tc.wantBusinessChannelPresent {
				t.Fatalf("BusinessChannel presence = %t, want %t", gotBusinessChannelPresent, tc.wantBusinessChannelPresent)
			}
			if gotBusinessChannel != tc.wantBusinessChannel {
				t.Fatalf("BusinessChannel = %q, want %q", gotBusinessChannel, tc.wantBusinessChannel)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateLostResponseRequiresOwnershipProof(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if createCalls.Load() == 0 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "external@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			createCalls.Add(1)
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("response writer does not support hijacking")
				return
			}
			connection, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack connection: %s", err)
				return
			}
			_ = connection.Close()
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "ownership verification failed") || !strings.Contains(err.Error(), "terraform import") {
		t.Fatalf("expected an ownership diagnostic with import recovery, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("account without ownership proof was adopted with ID %q", d.Id())
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserCreateLostResponseExistingAccountRequiresImport(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if createCalls.Load() == 0 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			createCalls.Add(1)
			connection, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Errorf("hijack connection: %s", err)
				return
			}
			_ = connection.Close()
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "terraform import") {
		t.Fatalf("expected an existing account to require import, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("resource ID = %q, want empty", d.Id())
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserCreateExistingAccountRecoveryRequiresImport(t *testing.T) {
	for _, mode := range []string{"LostResponse", "ExistedResponse"} {
		for _, tc := range []struct {
			name  string
			value interface{}
		}{
			{name: "password", value: "unit-test-password"},
			{name: "user_password", value: "Unit-test_1234"},
			{name: "is_local_admin", value: false},
			{name: "auto_lock_time", value: "2035-01-01 00:00:00"},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				var createCalls atomic.Int32
				client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse request: %s", err)
					}
					switch r.Form.Get("Action") {
					case "DescribeUsers":
						if createCalls.Load() == 0 {
							ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
							return
						}
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{
							"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
						})
					case "CreateUsers":
						createCalls.Add(1)
						if mode == "LostResponse" {
							connection, _, err := w.(http.Hijacker).Hijack()
							if err != nil {
								t.Errorf("hijack connection: %s", err)
								return
							}
							_ = connection.Close()
							return
						}
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{
							"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
								"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
							}}},
						})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				})
				r := ecd.ResourceUser()
				config := map[string]interface{}{
					"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", tc.name: tc.value,
				}
				diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
				if err != nil {
					t.Fatal(err)
				}
				diff.RawConfig = ecdUserUnitRawConfig(r, config)
				d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
				d.MarkNewResource()
				err = r.Create(d, client)
				if err == nil || !strings.Contains(err.Error(), "terraform import") {
					t.Fatalf("expected existing-account recovery to require import, got %v", err)
				}
				if d.Id() != "" {
					t.Fatalf("resource ID = %q, want empty", d.Id())
				}
				if got := createCalls.Load(); got != 1 {
					t.Fatalf("CreateUsers calls = %d, want 1", got)
				}
			})
		}
	}
}

func TestUnitAlicloudECDUserCreateLostResponseNotFoundRetriesOnce(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
		case "CreateUsers":
			createCalls.Add(1)
			connection, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Errorf("hijack connection: %s", err)
				return
			}
			_ = connection.Close()
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil {
		t.Fatal("expected the single bounded transport retry to fail while Describe remains NotFound")
	}
	if d.Id() != "" {
		t.Fatalf("missing account was adopted with ID %q", d.Id())
	}
	if got := createCalls.Load(); got != 2 {
		t.Fatalf("CreateUsers calls = %d, want one initial attempt and one bounded retry", got)
	}
}

func TestUnitAlicloudECDUserCreatePersistentInternalErrorNotFoundRetriesOnce(t *testing.T) {
	var createCalls, describeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			describeCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
		case "CreateUsers":
			if got, want := describeCalls.Load(), createCalls.Load()+1; got != want {
				t.Errorf("DescribeUsers calls before CreateUsers attempt %d = %d, want %d", createCalls.Load()+1, got, want)
			}
			createCalls.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "INTERNAL_ERROR", "Message": "persistent Create failure"})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil {
		t.Fatal("expected persistent INTERNAL_ERROR to exhaust the single bounded retry")
	}
	if d.Id() != "" {
		t.Fatalf("missing account was adopted with ID %q", d.Id())
	}
	if got := createCalls.Load(); got != 2 {
		t.Fatalf("CreateUsers calls = %d, want one initial attempt and one bounded retry", got)
	}
	if got := describeCalls.Load(); got != 3 {
		t.Fatalf("DescribeUsers calls = %d, want pre-create check and recovery after each failed attempt", got)
	}
}

func TestUnitAlicloudECDUserCreateDoesNotRetryNonExactInternalErrorCode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    string
		message string
	}{
		{name: "different code with trigger text", code: "InvalidParameter", message: "terminal rejection: INTERNAL_ERROR"},
		{name: "prefix code", code: "INTERNAL", message: "terminal rejection"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls, describeCalls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					describeCalls.Add(1)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				case "CreateUsers":
					if got, want := describeCalls.Load(), createCalls.Load()+1; got != want {
						t.Errorf("DescribeUsers calls before CreateUsers attempt %d = %d, want %d", createCalls.Load()+1, got, want)
					}
					createCalls.Add(1)
					w.WriteHeader(http.StatusBadRequest)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": tc.code, "Message": tc.message})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
			})
			d.MarkNewResource()
			err := r.Create(d, client)
			if err == nil {
				t.Fatal("expected non-exact INTERNAL_ERROR Code to fail without retry")
			}
			if d.Id() != "" {
				t.Fatalf("missing account was adopted with ID %q", d.Id())
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want only the initial attempt", got)
			}
			if got := describeCalls.Load(); got != 2 {
				t.Fatalf("DescribeUsers calls = %d, want pre-create check and one recovery attempt", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateRetriesTransientErrorsWithRecovery(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		code       string
		transport  bool
	}{
		{name: "INTERNAL_ERROR", statusCode: http.StatusBadRequest, code: "INTERNAL_ERROR"},
		{name: "ThrottlingUser", statusCode: http.StatusBadRequest, code: "Throttling.User"},
		{name: "ServiceUnavailable", statusCode: http.StatusServiceUnavailable, code: "ServiceUnavailable"},
		{name: "Server5xx", statusCode: http.StatusInternalServerError, code: "InternalError"},
		{name: "Transport", transport: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls atomic.Int32
			var createSucceeded atomic.Bool
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if !createSucceeded.Load() {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
					})
				case "CreateUsers":
					call := createCalls.Add(1)
					if call == 1 {
						if tc.transport {
							connection, _, err := w.(http.Hijacker).Hijack()
							if err != nil {
								t.Errorf("hijack connection: %s", err)
								return
							}
							_ = connection.Close()
							return
						}
						w.WriteHeader(tc.statusCode)
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": tc.code, "Message": "transient Create failure"})
						return
					}
					createSucceeded.Store(true)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
			})
			d.MarkNewResource()
			if err := r.Create(d, client); err != nil {
				t.Fatalf("create after transient failure: %v", err)
			}
			if d.Id() != "unit-user" {
				t.Fatalf("resource ID = %q, want unit-user", d.Id())
			}
			if got := createCalls.Load(); got != 2 {
				t.Fatalf("CreateUsers calls = %d, want one transient failure and one successful retry", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateRetryDoesNotAdoptExistingRecoveredRequest(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if createCalls.Load() < 2 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			call := createCalls.Add(1)
			if call == 1 {
				connection, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Errorf("hijack connection: %s", err)
					return
				}
				_ = connection.Close()
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
					"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
				}}},
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "ExistedEndUserId") || !strings.Contains(err.Error(), "terraform import") {
		t.Fatalf("expected the recovered existing request to require import, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("resource ID = %q, want empty", d.Id())
	}
	if got := createCalls.Load(); got != 2 {
		t.Fatalf("CreateUsers calls = %d, want 2", got)
	}
}

func TestUnitAlicloudECDUserCreateRetriesThrottling(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if createCalls.Load() == 0 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			call := createCalls.Add(1)
			if call == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "Throttling", "Message": "request was throttled"})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	if err := r.Create(d, client); err != nil {
		t.Fatalf("create after a throttled first attempt: %v", err)
	}
	if d.Id() != "unit-user" {
		t.Fatalf("resource ID = %q, want unit-user", d.Id())
	}
	if got := createCalls.Load(); got != 2 {
		t.Fatalf("CreateUsers calls = %d, want one throttled attempt and one successful retry", got)
	}
}

func TestUnitAlicloudECDUserCreateExistedResponseDoesNotAdopt(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
		case "CreateUsers":
			createCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
					"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
				}}},
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "ExistedEndUserId") || !strings.Contains(err.Error(), "out of Terraform state") {
		t.Fatalf("expected ExistedEndUserId to remain out of state with recovery guidance, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("concurrently existing account was adopted with ID %q", d.Id())
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserCreateExistedRecoveryReturnsDescribeError(t *testing.T) {
	var createCalls atomic.Int32
	var describeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if describeCalls.Add(1) == 1 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			w.WriteHeader(http.StatusForbidden)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "AccessDenied", "Message": "recovery read denied"})
		case "CreateUsers":
			createCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
					"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
				}}},
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil {
		t.Fatal("expected the recovery Describe error")
	}
	for _, want := range []string{"ExistedEndUserId", "account already exists", "AccessDenied", "recovery read denied", "Create result is unknown", "terraform import"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("expected error to contain %q, got %v", want, err)
		}
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
	if got := describeCalls.Load(); got != 2 {
		t.Fatalf("DescribeUsers calls = %d, want preflight and recovery reads", got)
	}
	if d.Id() != "" {
		t.Fatalf("resource ID = %q, want empty after failed recovery", d.Id())
	}
}

func TestUnitAlicloudECDUserCreateRecoveryReadFailureDoesNotReplayCreate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		code       string
		message    string
		disconnect bool
	}{
		{name: "non retryable read", statusCode: 400, code: "InvalidParameter", message: "read-invalid"},
		{name: "retryable read", statusCode: 500, code: "InternalError", message: "read-unavailable"},
		{name: "transport read", disconnect: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls atomic.Int32
			var describeCalls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if describeCalls.Add(1) == 1 {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					if tc.disconnect {
						connection, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("hijack recovery response: %s", err)
							return
						}
						_ = connection.Close()
						return
					}
					w.WriteHeader(tc.statusCode)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": tc.code, "Message": tc.message})
				case "CreateUsers":
					createCalls.Add(1)
					w.WriteHeader(http.StatusInternalServerError)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "InternalError", "Message": "create-original-failure"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
			})
			d.MarkNewResource()
			err := r.Create(d, client)
			if err == nil || !strings.Contains(err.Error(), "create-original-failure") || !strings.Contains(err.Error(), tc.message) || !strings.Contains(err.Error(), "Create result is unknown") {
				t.Fatalf("expected both Create and recovery Describe errors with unknown-result guidance, got %v", err)
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want no replay after recovery read failure", got)
			}
			if d.Id() != "" {
				t.Fatalf("resource ID = %q, want empty", d.Id())
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateExistedResponseWithMatchingConfigurationRequiresImport(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if createCalls.Load() == 0 {
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			createCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
					"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
				}}},
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "ExistedEndUserId") || !strings.Contains(err.Error(), "terraform import") {
		t.Fatalf("expected a matching existing account to require import, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("resource ID = %q, want empty", d.Id())
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
}

func TestUnitAlicloudECDUserCreateRecoveryHandlesNullEmptyAndGroups(t *testing.T) {
	for _, mode := range []string{"LostResponse", "ExistedResponse"} {
		for _, tc := range []struct {
			name    string
			config  map[string]interface{}
			remote  map[string]interface{}
			wantErr string
		}{
			{
				name:   "explicit empty values with omitted response fields",
				config: map[string]interface{}{"phone": "", "org_id": "", "remark": ""},
				remote: map[string]interface{}{},
			},
			{
				name:   "explicit empty values with null response fields",
				config: map[string]interface{}{"phone": "", "org_id": "", "remark": ""},
				remote: map[string]interface{}{"Phone": nil, "OrgId": nil, "Remark": nil},
			},
			{
				name:    "nonempty value with null response field",
				config:  map[string]interface{}{"remark": "configured"},
				remote:  map[string]interface{}{"Remark": nil},
				wantErr: "remark does not match",
			},
			{
				name:   "matching group set in different order",
				config: map[string]interface{}{"group_id_list": []interface{}{"ug-a", "ug-b"}},
				remote: map[string]interface{}{"Groups": []interface{}{map[string]interface{}{"GroupId": "ug-b"}, map[string]interface{}{"GroupId": "ug-a"}}},
			},
			{
				name:    "mismatched group set",
				config:  map[string]interface{}{"group_id_list": []interface{}{"ug-a"}},
				remote:  map[string]interface{}{"Groups": []interface{}{map[string]interface{}{"GroupId": "ug-b"}}},
				wantErr: "group_id_list does not match",
			},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				var createCalls atomic.Int32
				remote := map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}
				for key, value := range tc.remote {
					remote[key] = value
				}
				client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse request: %s", err)
					}
					switch r.Form.Get("Action") {
					case "DescribeUsers":
						if createCalls.Load() == 0 {
							ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
							return
						}
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{remote}})
					case "CreateUsers":
						createCalls.Add(1)
						if mode == "LostResponse" {
							connection, _, err := w.(http.Hijacker).Hijack()
							if err != nil {
								t.Errorf("hijack connection: %s", err)
								return
							}
							_ = connection.Close()
							return
						}
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{
							"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
								"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
							}}},
						})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				})
				r := ecd.ResourceUser()
				config := map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked"}
				for key, value := range tc.config {
					config[key] = value
				}
				diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
				if err != nil {
					t.Fatal(err)
				}
				diff.RawConfig = ecdUserUnitRawConfig(r, config)
				d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
				for name := range tc.config {
					value := d.GetRawConfig().GetAttr(name)
					if !value.IsKnown() || value.IsNull() {
						t.Fatalf("raw config %s must be explicitly present", name)
					}
				}
				d.MarkNewResource()
				err = r.Create(d, client)
				if err == nil || !strings.Contains(err.Error(), "terraform import") {
					t.Fatalf("expected existing-account recovery to require import, got %v", err)
				}
				if tc.wantErr != "" && (!strings.Contains(err.Error(), tc.wantErr) || !strings.Contains(err.Error(), "ownership verification failed")) {
					t.Fatalf("expected ownership mismatch containing %q, got %v", tc.wantErr, err)
				}
				if d.Id() != "" {
					t.Fatalf("existing account was adopted with ID %q", d.Id())
				}
				if got := createCalls.Load(); got != 1 {
					t.Fatalf("CreateUsers calls = %d, want 1", got)
				}
			})
		}
	}
}

func TestUnitAlicloudECDUserCreateRecoveryRejectsStatusMismatch(t *testing.T) {
	for _, mode := range []string{"LostResponse", "ExistedResponse"} {
		t.Run(mode, func(t *testing.T) {
			var createCalls atomic.Int32
			var stateWriteCalls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if createCalls.Load() == 0 {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 9, "Groups": []interface{}{}}},
					})
				case "CreateUsers":
					createCalls.Add(1)
					if mode == "LostResponse" {
						connection, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("hijack connection: %s", err)
							return
						}
						_ = connection.Close()
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
							"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
						}}},
					})
				case "LockUsers", "UnlockUsers":
					stateWriteCalls.Add(1)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
			d.MarkNewResource()
			err = r.Create(d, client)
			if err == nil || !strings.Contains(err.Error(), "status does not match") {
				t.Fatalf("expected Status mismatch to block recovery, got %v", err)
			}
			if d.Id() != "" {
				t.Fatalf("Status-mismatched external account was adopted with ID %q", d.Id())
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want 1", got)
			}
			if got := stateWriteCalls.Load(); got != 0 {
				t.Fatalf("Lock/Unlock calls = %d, want 0", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateRecoveryRejectsExistingAccountBeforeStatusWrites(t *testing.T) {
	for _, mode := range []string{"LostResponse", "ExistedResponse"} {
		t.Run(mode, func(t *testing.T) {
			var createCalls atomic.Int32
			var lockCalls atomic.Int32
			var unlockCalls atomic.Int32
			var remoteLocked atomic.Bool
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if createCalls.Load() == 0 {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					status := 0
					if remoteLocked.Load() {
						status = 9
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": status, "Groups": []interface{}{}}},
					})
				case "CreateUsers":
					createCalls.Add(1)
					if mode == "LostResponse" {
						connection, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("hijack connection: %s", err)
							return
						}
						_ = connection.Close()
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
							"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
						}}},
					})
				case "LockUsers":
					lockCalls.Add(1)
					if got := r.Form.Get("LogoutSession"); got != "true" {
						t.Errorf("LogoutSession = %q, want true", got)
					}
					remoteLocked.Store(true)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				case "UnlockUsers":
					unlockCalls.Add(1)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "logout_session": true,
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
			d.MarkNewResource()
			err = r.Create(d, client)
			if err == nil || !strings.Contains(err.Error(), "terraform import") {
				t.Fatalf("expected existing-account recovery to require import, got %v", err)
			}
			if d.Id() != "" {
				t.Fatalf("resource ID = %q, want empty", d.Id())
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want 1", got)
			}
			if got := lockCalls.Load(); got != 0 {
				t.Fatalf("LockUsers calls = %d, want 0", got)
			}
			if got := unlockCalls.Load(); got != 0 {
				t.Fatalf("UnlockUsers calls = %d, want 0", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateRecoveryRejectsExplicitEmptyRemarkMismatch(t *testing.T) {
	for _, mode := range []string{"LostResponse", "ExistedResponse"} {
		t.Run(mode, func(t *testing.T) {
			var createCalls atomic.Int32
			var stateWriteCalls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				switch r.Form.Get("Action") {
				case "DescribeUsers":
					if createCalls.Load() == 0 {
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Remark": "external", "Groups": []interface{}{}}},
					})
				case "CreateUsers":
					createCalls.Add(1)
					if mode == "LostResponse" {
						connection, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("hijack connection: %s", err)
							return
						}
						_ = connection.Close()
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"CreateResult": map[string]interface{}{"FailedUsers": []interface{}{map[string]interface{}{
							"EndUserId": "unit-user", "ErrorCode": "ExistedEndUserId", "ErrorMessage": "account already exists",
						}}},
					})
				case "LockUsers", "UnlockUsers":
					stateWriteCalls.Add(1)
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := ecd.ResourceUser()
			config := map[string]interface{}{
				"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "remark": "",
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ecdUserUnitRawConfig(r, config)
			d, _ := schema.InternalMap(r.Schema).Data(nil, diff)
			d.MarkNewResource()
			err = r.Create(d, client)
			if err == nil || !strings.Contains(err.Error(), "remark does not match") {
				t.Fatalf("expected explicit empty remark mismatch to block recovery, got %v", err)
			}
			if d.Id() != "" {
				t.Fatalf("remark-mismatched external account was adopted with ID %q", d.Id())
			}
			if got := createCalls.Load(); got != 1 {
				t.Fatalf("CreateUsers calls = %d, want 1", got)
			}
			if got := stateWriteCalls.Load(); got != 0 {
				t.Fatalf("Lock/Unlock calls = %d, want 0", got)
			}
		})
	}
}

func TestUnitAlicloudECDUserCreateRejectsPreexistingUser(t *testing.T) {
	var createCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "CreateUsers":
			createCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	err := r.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "ExistedEndUserId") {
		t.Fatalf("expected ExistedEndUserId error, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("preexisting account was adopted with ID %q", d.Id())
	}
	if got := createCalls.Load(); got != 0 {
		t.Fatalf("CreateUsers calls = %d, want no create for a preexisting account", got)
	}
}

func TestUnitAlicloudECDUserUpdateRejectsMissingStatus(t *testing.T) {
	var writeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if r.Form.Get("Action") != "DescribeUsers" {
			writeCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
			return
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{
			"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Groups": []interface{}{}}},
		})
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "auto_lock_time": "2035-01-01 00:00:00",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "auto_lock_time": "2036-01-01",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() {
		t.Fatal("expected missing Status to fail before any remote write")
	}
	if got := writeCalls.Load(); got != 0 {
		t.Fatalf("remote write calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserReadRejectsMissingStatus(t *testing.T) {
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{
			"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Groups": []interface{}{}}},
		})
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com"})
	d.SetId("unit-user")
	if err := r.Read(d, client); err == nil {
		t.Fatal("expected missing Status to fail Read")
	}
	if got := d.Get("status"); got == "Unlocked" {
		t.Fatal("missing Status was silently converted to Unlocked")
	}
}

func TestUnitAlicloudECDUserRejectsInvalidRemoteStatus(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value interface{}
	}{
		{name: "Null", value: nil},
		{name: "EmptyString", value: ""},
		{name: "Fraction", value: 0.5},
		{name: "UnknownInteger", value: 1},
		{name: "InvalidString", value: "invalid"},
		{name: "FractionalJSONNumber", value: json.Number("0.5")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newClient := func(writeCalls *atomic.Int32) *tfclient.AliyunClient {
				return ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse request: %s", err)
					}
					if r.Form.Get("Action") != "DescribeUsers" {
						writeCalls.Add(1)
						ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
						return
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": tc.value, "Groups": []interface{}{}}},
					})
				})
			}
			t.Run("Read", func(t *testing.T) {
				var writeCalls atomic.Int32
				r := ecd.ResourceUser()
				d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com"})
				d.SetId("unit-user")
				if err := r.Read(d, newClient(&writeCalls)); err == nil {
					t.Fatal("expected invalid Status to fail Read")
				}
				if got := d.Get("status"); got == "Unlocked" {
					t.Fatal("invalid Status was silently converted to Unlocked")
				}
			})
			t.Run("Update", func(t *testing.T) {
				var writeCalls atomic.Int32
				r := ecd.ResourceUser()
				priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
					"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "auto_lock_time": "2035-01-01 00:00:00",
				})
				priorData.SetId("unit-user")
				prior := priorData.State()
				config := map[string]interface{}{
					"end_user_id": "unit-user", "email": "unit@example.com", "auto_lock_time": "2036-01-01",
				}
				client := newClient(&writeCalls)
				diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
				if err != nil {
					t.Fatal(err)
				}
				diff.RawConfig = ecdUserUnitRawConfig(r, config)
				_, diags := r.Apply(context.Background(), prior, diff, client)
				if !diags.HasError() {
					t.Fatal("expected invalid Status to fail before any remote write")
				}
				if got := writeCalls.Load(); got != 0 {
					t.Fatalf("remote write calls = %d, want 0", got)
				}
			})
			t.Run("StateRefresh", func(t *testing.T) {
				var writeCalls atomic.Int32
				_, _, err := ecd.NewEdsUserService(newClient(&writeCalls)).EcdUserStateRefreshFunc("unit-user")()
				if err == nil {
					t.Fatal("expected invalid Status to fail StateRefresh")
				}
			})
		})
	}
}

func TestUnitAlicloudECDUserUpdateRejectsLockedDriftWithoutStatusChange(t *testing.T) {
	var writeCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if r.Form.Get("Action") != "DescribeUsers" {
			writeCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
			return
		}
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{
			"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 9, "Groups": []interface{}{}}},
		})
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked", "auto_lock_time": "2035-01-01 00:00:00",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "auto_lock_time": "2036-01-01",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() {
		t.Fatal("expected locked drift without an explicit status change to be rejected")
	}
	if got := writeCalls.Load(); got != 0 {
		t.Fatalf("remote write calls = %d, want 0", got)
	}
}

func TestUnitAlicloudECDUserUpdateDoesNotLockOnComputedStatus(t *testing.T) {
	var unlockCalls atomic.Int32
	var lockCalls atomic.Int32
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}},
			})
		case "UnlockUsers":
			unlockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		case "LockUsers":
			lockCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Locked", "auto_lock_time": "2035-01-01 00:00:00",
	})
	priorData.SetId("unit-user")
	prior := priorData.State()
	config := map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "auto_lock_time": "2036-01-01",
	}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("apply: %v", diags)
	}
	if got := unlockCalls.Load(); got != 1 {
		t.Fatalf("UnlockUsers calls = %d, want 1 to update AutoLockTime", got)
	}
	if got := lockCalls.Load(); got != 0 {
		t.Fatalf("LockUsers calls = %d, want no lock driven by computed old state", got)
	}
}

func TestUnitAlicloudECDUserCreateWaitSharesDeadlineAndCancellation(t *testing.T) {
	var createCalls atomic.Int32
	var describeCalls atomic.Int32
	waitStarted := make(chan struct{})
	waitCanceled := make(chan struct{})
	var startOnce sync.Once
	var cancelOnce sync.Once
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		switch r.Form.Get("Action") {
		case "DescribeUsers":
			if describeCalls.Add(1) == 1 {
				time.Sleep(200 * time.Millisecond)
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
				return
			}
			startOnce.Do(func() { close(waitStarted) })
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(waitCanceled) })
				return
			case <-time.After(15 * time.Second):
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Users": []interface{}{}})
			}
		case "CreateUsers":
			createCalls.Add(1)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := ecd.ResourceUser()
	createTimeout := 5500 * time.Millisecond
	r.Timeouts = &schema.ResourceTimeout{Create: &createTimeout}
	config := map[string]interface{}{"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked"}
	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	started := time.Now()
	_, diags := r.Apply(context.Background(), nil, diff, client)
	elapsed := time.Since(started)
	if !diags.HasError() {
		t.Fatal("expected Create waiting to stop at the shared operation deadline")
	}
	if elapsed > 7*time.Second {
		t.Fatalf("Create took %s; waiting restarted the operation budget", elapsed)
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateUsers calls = %d, want 1", got)
	}
	if got := describeCalls.Load(); got != 2 {
		t.Fatalf("DescribeUsers calls = %d, want delayed preflight and one waiting refresh", got)
	}
	select {
	case <-waitStarted:
	default:
		t.Fatal("the waiting refresh was not started")
	}
	select {
	case <-waitCanceled:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the waiting DescribeUsers request did not receive the Create cancellation")
	}
}

func TestUnitAlicloudECDUserCreateDoesNotSetIDAfterReturningError(t *testing.T) {
	var describeCalls atomic.Int32
	recoveryStarted := make(chan struct{})
	releaseRecovery := make(chan struct{})
	recoveryDone := make(chan struct{})
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if r.Form.Get("Action") != "CreateUsers" {
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		ecdUserUnitWriteJSON(t, w, map[string]interface{}{"Code": "InternalError", "Message": "create failed before recovery"})
	})
	r := ecd.ResourceUser()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"end_user_id": "unit-user", "email": "unit@example.com", "status": "Unlocked",
	})
	d.MarkNewResource()
	timeoutPatch := gomonkey.ApplyMethod(reflect.TypeOf(d), "Timeout", func(_ *schema.ResourceData, _ string) time.Duration {
		return 500 * time.Millisecond
	})
	defer timeoutPatch.Reset()
	describePatch := gomonkey.ApplyMethod(reflect.TypeOf(&ecd.EdsUserService{}), "DescribeEcdUserWithContext", func(_ *ecd.EdsUserService, _ context.Context, _ string, _ ...string) (map[string]interface{}, error) {
		if describeCalls.Add(1) == 1 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ECD", "unit-user"), errs.NotFoundWithResponse, map[string]interface{}{"Users": []interface{}{}})
		}
		close(recoveryStarted)
		<-releaseRecovery
		defer close(recoveryDone)
		return map[string]interface{}{"EndUserId": "unit-user", "Email": "unit@example.com", "Status": 0, "Groups": []interface{}{}}, nil
	})
	defer describePatch.Reset()
	err := r.Create(d, client)
	if err == nil {
		t.Fatal("expected Create to return an error while recovery is blocked")
	}
	if d.Id() != "" {
		t.Fatalf("resource ID = %q when Create returned, want empty", d.Id())
	}
	select {
	case <-recoveryStarted:
	default:
		t.Fatal("recovery Describe was not started")
	}
	close(releaseRecovery)
	select {
	case <-recoveryDone:
	case <-time.After(time.Second):
		t.Fatal("recovery Describe did not finish")
	}
	assert.Never(t, func() bool {
		return d.Id() != ""
	}, 100*time.Millisecond, 10*time.Millisecond, "late recovery mutated the resource ID after Create returned")
}

func ecdUserUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := &sync.Map{}
	endpoints.Store("eds_user", endpoint)
	conf := &clientconfig.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := tfclient.NewClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func ecdUserUnitRawConfig(r *schema.Resource, config map[string]interface{}) cty.Value {
	implied := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value, len(r.Schema)+1)
	for name := range r.Schema {
		values[name] = cty.NullVal(implied.AttributeType(name))
	}
	if implied.HasAttribute("timeouts") {
		values["timeouts"] = cty.NullVal(implied.AttributeType("timeouts"))
	}
	for name, value := range config {
		switch v := value.(type) {
		case string:
			values[name] = cty.StringVal(v)
		case bool:
			values[name] = cty.BoolVal(v)
		case int:
			values[name] = cty.NumberIntVal(int64(v))
		case []interface{}:
			if len(v) == 0 {
				values[name] = cty.SetValEmpty(implied.AttributeType(name).ElementType())
				continue
			}
			items := make([]cty.Value, 0, len(v))
			for _, item := range v {
				items = append(items, cty.StringVal(item.(string)))
			}
			values[name] = cty.SetVal(items)
		}
	}
	return cty.ObjectVal(values)
}

func ecdUserUnitDataWithRawConfig(r *schema.Resource, diff *terraform.InstanceDiff) *schema.ResourceData {
	config := make(map[string]interface{})
	for name, attribute := range diff.Attributes {
		if name == "status" || name == "auto_lock_time" || name == "logout_session" {
			config[name] = attribute.New
		}
	}
	diff.RawConfig = ecdUserUnitRawConfig(r, config)
	data, _ := schema.InternalMap(r.Schema).Data(nil, diff)
	return data
}

func ecdUserUnitWriteJSON(t *testing.T, w http.ResponseWriter, value map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("write response: %s", err)
	}
}

func TestUnitAlicloudECDUserDescribePaginationSharesDeadline(t *testing.T) {
	var describeCalls atomic.Int32
	secondRequestCanceled := make(chan struct{})
	var cancelOnce sync.Once
	client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		if got := r.Form.Get("Action"); got != "DescribeUsers" {
			t.Errorf("unexpected action %q", got)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		call := describeCalls.Add(1)
		if call == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "retry once"}); err != nil {
				t.Errorf("write retryable response: %s", err)
			}
			return
		}
		if call == 2 {
			time.Sleep(250 * time.Millisecond)
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"NextToken": "page-2",
				"Users":     []interface{}{map[string]interface{}{"EndUserId": "other-user"}},
			})
			return
		}
		select {
		case <-r.Context().Done():
			cancelOnce.Do(func() { close(secondRequestCanceled) })
			return
		case <-time.After(10 * time.Second):
			ecdUserUnitWriteJSON(t, w, map[string]interface{}{
				"Users": []interface{}{map[string]interface{}{"EndUserId": "other-user"}},
			})
		}
	})
	service := ecd.NewEdsUserService(client)
	var requestedTimeout time.Duration
	patches := gomonkey.ApplyFunc(context.WithTimeout, func(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
		requestedTimeout = timeout
		return context.WithDeadline(parent, time.Now().Add(4*time.Second))
	})
	defer patches.Reset()
	started := time.Now()
	_, err := service.DescribeEcdUser("unit-user")
	elapsed := time.Since(started)
	if requestedTimeout != 5*time.Minute {
		t.Fatalf("legacy DescribeUsers timeout = %s, want one 5-minute budget", requestedTimeout)
	}
	if err == nil {
		t.Fatal("expected the shared pagination deadline to stop the read")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("paginated read took %s; the second page restarted the operation budget", elapsed)
	}
	if got := describeCalls.Load(); got != 3 {
		t.Fatalf("DescribeUsers calls = %d, want one retry, the next page, and its canceled successor", got)
	}
	select {
	case <-secondRequestCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight second page was not canceled with the operation deadline")
	}
}

func TestUnitAlicloudECDUserDescribePagination(t *testing.T) {
	for _, tc := range []struct {
		name        string
		withContext bool
	}{
		{name: "Legacy"},
		{name: "Context", withContext: true},
	} {
		t.Run(tc.name+"LaterPageHit", func(t *testing.T) {
			var calls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				call := calls.Add(1)
				if call == 1 {
					if got := r.Form.Get("NextToken"); got != "" {
						t.Errorf("first NextToken = %q, want empty", got)
					}
					ecdUserUnitWriteJSON(t, w, map[string]interface{}{
						"NextToken": "page-2",
						"Users":     []interface{}{map[string]interface{}{"EndUserId": "other-user"}},
					})
					return
				}
				if got := r.Form.Get("NextToken"); got != "page-2" {
					t.Errorf("second NextToken = %q, want page-2", got)
				}
				ecdUserUnitWriteJSON(t, w, map[string]interface{}{
					"Users": []interface{}{map[string]interface{}{"EndUserId": "unit-user", "Status": 0}},
				})
			})
			service := ecd.NewEdsUserService(client)
			var object map[string]interface{}
			var err error
			if tc.withContext {
				object, err = service.DescribeEcdUserWithContext(context.Background(), "unit-user")
			} else {
				object, err = service.DescribeEcdUser("unit-user")
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(object["EndUserId"]); got != "unit-user" {
				t.Fatalf("selected EndUserId = %q, want unit-user", got)
			}
			if got := calls.Load(); got != 2 {
				t.Fatalf("DescribeUsers calls = %d, want 2", got)
			}
		})
		t.Run(tc.name+"TerminalNotFound", func(t *testing.T) {
			var calls atomic.Int32
			client := ecdUserUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				call := calls.Add(1)
				response := map[string]interface{}{
					"Users": []interface{}{map[string]interface{}{"EndUserId": "other-user"}},
				}
				if call == 1 {
					response["NextToken"] = "page-2"
				}
				ecdUserUnitWriteJSON(t, w, response)
			})
			service := ecd.NewEdsUserService(client)
			var err error
			if tc.withContext {
				_, err = service.DescribeEcdUserWithContext(context.Background(), "unit-user")
			} else {
				_, err = service.DescribeEcdUser("unit-user")
			}
			if !errs.NotFoundError(err) {
				t.Fatalf("terminal pagination error = %v, want NotFound", err)
			}
			if got := calls.Load(); got != 2 {
				t.Fatalf("DescribeUsers calls = %d, want 2", got)
			}
		})
	}
}

func TestAccAliCloudECDUser_complete0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	var v map[string]interface{}
	resourceId := "alicloud_ecd_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudECDUserMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecd.NewEdsUserService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcdUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccecduser%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudECDUserBasicDependence0)

	fixtureClient := ecdTestPolicyGroupClient(t)
	groupIds := make([]string, 0, 2)
	defer func() {
		for _, id := range groupIds {
			if err := removeEcdUserGroupForTest(fixtureClient, id); err != nil {
				t.Errorf("failed to remove ECD user group %s: %s", id, err)
			}
		}
	}()
	for i := 0; i < 2; i++ {
		groupId, err := createEcdUserGroupForTest(fixtureClient, fmt.Sprintf("tf_testaccecdusergroup%d_%d", rand, i))
		if err != nil {
			t.Fatalf("failed to create user group fixture: %s", err)
		}
		groupIds = append(groupIds, groupId)
	}
	orgId := ecdUserManageableOrgIdForTest(t, fixtureClient)
	var orgBId string
	defer func() {
		if orgBId != "" {
			if err := removeEcdUserOrgForTest(fixtureClient, orgBId); err != nil {
				t.Errorf("failed to remove ECD organization %s: %s", orgBId, err)
			}
		}
	}()
	orgBId, err := createEcdUserOrgForTest(fixtureClient, orgId, fmt.Sprintf("tf_testaccecduserorg%d", rand))
	if err != nil {
		t.Fatalf("failed to create second ECD organization fixture: %s", err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"end_user_id":          name,
					"email":                fmt.Sprintf("tf_testacc_%d@example.com", rand),
					"phone":                fmt.Sprintf("158016%d", rand),
					"user_password":        "Example_1234",
					"owner_type":           "Normal",
					"org_id":               orgId,
					"real_nick_name":       "tf-test-nick",
					"remark":               "tf-test-remark",
					"is_local_admin":       true,
					"password_expire_days": 30,
					"auto_lock_time":       "2035-01-01 00:00:00",
					"business_channel":     "ENTERPRISE",
					"group_id_list":        []string{groupIds[0]},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"end_user_id":          name,
						"email":                fmt.Sprintf("tf_testacc_%d@example.com", rand),
						"phone":                fmt.Sprintf("158016%d", rand),
						"owner_type":           "Normal",
						"org_id":               orgId,
						"real_nick_name":       "tf-test-nick",
						"remark":               "tf-test-remark",
						"is_local_admin":       "true",
						"password_expire_days": "30",
						"auto_lock_time":       "2035-01-01 00:00:00",
						"business_channel":     "ENTERPRISE",
						"group_id_list.#":      "1",
						"status":               "Unlocked",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[0]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				// Ordinary managed-state drift is corrected by the next apply;
				// the dedicated importGroupAuthoritative case persists and uses imported state.
				PreConfig: func() {
					if err := joinEcdUserGroupForTest(fixtureClient, groupIds[1], name); err != nil {
						t.Fatalf("failed to join out-of-band ECD user group: %s", err)
					}
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_id_list.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[0]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_id_list": []string{groupIds[1]},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_id_list.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[1]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_id_list": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_id_list.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[1]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":         "Locked",
					"logout_session": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":         "Locked",
						"logout_session": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Unlocked",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":         "Unlocked",
						"auto_lock_time": "2035-01-01 00:00:00",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":         "Locked",
					"logout_session": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":         "Locked",
						"logout_session": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_lock_time": "2036-01-01",
					"group_id_list":  []string{groupIds[0]},
				}),
				ExpectError: regexp.MustCompile(`changing auto_lock_time of a locked account is not supported`),
			},
			{
				// The rejected guarded update must not have changed the remote
				// group membership before returning the guard error.
				PreConfig: func() {
					groups := ecdUserGroupIdsForTest(t, fixtureClient, name)
					if len(groups) != 1 || groups[0] != groupIds[1] {
						t.Fatalf("rejected guarded update changed remote groups: got %v, want [%s]", groups, groupIds[1])
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"auto_lock_time": "2035-01-01 00:00:00",
					"group_id_list":  []string{groupIds[1]},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_id_list.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[1]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_lock_time": acctest.REMOVEKEY,
					"group_id_list":  []string{groupIds[0]},
				}),
				ExpectError: regexp.MustCompile(`removing auto_lock_time is not supported`),
			},
			{
				PreConfig: func() {
					groups := ecdUserGroupIdsForTest(t, fixtureClient, name)
					if len(groups) != 1 || groups[0] != groupIds[1] {
						t.Fatalf("rejected auto_lock_time removal changed remote groups: got %v, want [%s]", groups, groupIds[1])
					}
					object, err := ecd.NewEdsUserService(fixtureClient).DescribeEcdUser(name)
					if err != nil {
						t.Fatalf("failed to describe ECD user after rejected auto_lock_time removal: %s", err)
					}
					if got := fmt.Sprint(object["Status"]); got != "9" {
						t.Fatalf("rejected auto_lock_time removal changed remote status: got %s, want 9", got)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"auto_lock_time": "2035-01-01 00:00:00",
					"group_id_list":  []string{groupIds[1]},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":          "Locked",
						"auto_lock_time":  "2035-01-01 00:00:00",
						"group_id_list.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[1]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":         "Unlocked",
					"auto_lock_time": "2036-01-01",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_lock_time": "2036-01-01",
						"status":         "Unlocked",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":         "Locked",
					"logout_session": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":         "Locked",
						"logout_session": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_id_list": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_id_list.#": "0",
					}),
					func(*tfstate.State) error {
						if groups := ecdUserGroupIdsForTest(t, fixtureClient, name); len(groups) != 0 {
							return fmt.Errorf("explicit empty group_id_list left remote groups: %v", groups)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"owner_type":           acctest.REMOVEKEY,
					"org_id":               acctest.REMOVEKEY,
					"password_expire_days": acctest.REMOVEKEY,
					"real_nick_name":       acctest.REMOVEKEY,
					"remark":               acctest.REMOVEKEY,
					"group_id_list":        []string{groupIds[0]},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"owner_type":           "Normal",
						"org_id":               orgId,
						"password_expire_days": "30",
						"real_nick_name":       "tf-test-nick",
						"remark":               "tf-test-remark",
						"group_id_list.#":      "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[0]),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"owner_type": "CreateFromManager",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"owner_type": acctest.REMOVEKEY,
					"org_id":     orgBId,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"org_id":               acctest.REMOVEKEY,
					"password_expire_days": 60,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"password_expire_days": acctest.REMOVEKEY,
					"real_nick_name":       "tf-test-nick-b",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"real_nick_name": acctest.REMOVEKEY,
					"remark":         "tf-test-remark-b",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"remark":         "tf-test-remark",
					"is_local_admin": false,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"is_local_admin": true,
					"user_password":  "Example_5678",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"owner_type":           "Normal",
					"org_id":               orgId,
					"password_expire_days": 30,
					"real_nick_name":       "tf-test-nick",
					"remark":               "tf-test-remark",
					"user_password":        "Example_1234",
					"business_channel":     acctest.REMOVEKEY,
					"group_id_list":        []string{},
				}),
				Check: testAccCheck(map[string]string{
					"owner_type":           "Normal",
					"org_id":               orgId,
					"password_expire_days": "30",
					"real_nick_name":       "tf-test-nick",
					"remark":               "tf-test-remark",
					"business_channel":     "",
					"group_id_list.#":      "0",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_lock_time", "business_channel", "is_local_admin", "logout_session", "password", "user_password"},
			},
		},
	})
}

func TestAccAliCloudECDUser_importGroupAuthoritative(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	var v map[string]interface{}
	resourceId := "alicloud_ecd_user.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"status":          acctest.CHECKSET,
		"end_user_id":     acctest.CHECKSET,
		"group_id_list.#": acctest.CHECKSET,
	})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecd.NewEdsUserService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcdUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccecduser%d", rand)
	email := fmt.Sprintf("tf_testacc_%d@example.com", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudECDUserBasicDependence0)
	fixtureClient := ecdTestPolicyGroupClient(t)
	groupIds := make([]string, 0, 2)
	defer func() {
		for _, id := range groupIds {
			if err := removeEcdUserGroupForTest(fixtureClient, id); err != nil {
				t.Errorf("failed to remove ECD user group %s: %s", id, err)
			}
		}
	}()
	for i := 0; i < 2; i++ {
		groupId, err := createEcdUserGroupForTest(fixtureClient, fmt.Sprintf("tf_testaccecduserimport%d_%d", rand, i))
		if err != nil {
			t.Fatalf("failed to create user group fixture: %s", err)
		}
		groupIds = append(groupIds, groupId)
	}
	defer func() {
		if err := removeEcdUserForTest(fixtureClient, name); err != nil {
			t.Errorf("failed to remove ECD user fixture %s: %s", name, err)
		}
	}()
	if err := createEcdUserForTest(fixtureClient, name, email, groupIds[0]); err != nil {
		t.Fatalf("failed to create ECD user fixture: %s", err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateId:      name,
				ImportStatePersist: true,
				Config: testAccConfig(map[string]interface{}{
					"end_user_id":   name,
					"email":         email,
					"group_id_list": []string{groupIds[0]},
				}),
				ImportStateCheck: func(states []*tfstate.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d resources, want one user", len(states))
					}
					attributes := states[0].Attributes
					if attributes["group_id_list.#"] != "1" {
						return fmt.Errorf("imported group count = %q, want 1", attributes["group_id_list.#"])
					}
					for key, value := range attributes {
						if strings.HasPrefix(key, "group_id_list.") && value == groupIds[0] {
							return nil
						}
					}
					return fmt.Errorf("imported groups do not contain %s", groupIds[0])
				},
			},
			{
				PreConfig: func() {
					if err := joinEcdUserGroupForTest(fixtureClient, groupIds[1], name); err != nil {
						t.Fatalf("failed to join out-of-band ECD user group: %s", err)
					}
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"group_id_list.#": "1"}),
					resource.TestCheckTypeSetElemAttr(resourceId, "group_id_list.*", groupIds[0]),
					func(*tfstate.State) error {
						groups := ecdUserGroupIdsForTest(t, fixtureClient, name)
						if len(groups) != 1 || groups[0] != groupIds[0] {
							return fmt.Errorf("imported-state apply left remote groups %v, want [%s]", groups, groupIds[0])
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"business_channel"},
			},
		},
	})
}

func createEcdUserForTest(client *tfclient.AliyunClient, endUserId, email, groupId string) error {
	request := map[string]interface{}{
		"Users": []interface{}{map[string]interface{}{
			"EndUserId":   endUserId,
			"Email":       email,
			"GroupIdList": []string{groupId},
		}},
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "CreateUsers", nil, request, false)
	})
	logs.AddDebug("CreateUsers", response, request)
	if err != nil {
		return err
	}
	if result, ok := response["CreateResult"].(map[string]interface{}); ok {
		if failedUsers, ok := result["FailedUsers"].([]interface{}); ok {
			for _, item := range failedUsers {
				if failed, ok := item.(map[string]interface{}); ok && fmt.Sprint(failed["EndUserId"]) == endUserId {
					return fmt.Errorf("CreateUsers failed for %s: %v %v", endUserId, failed["ErrorCode"], failed["ErrorMessage"])
				}
			}
		}
	}
	return nil
}

func removeEcdUserForTest(client *tfclient.AliyunClient, endUserId string) error {
	_, err := ecd.NewEdsUserService(client).DescribeEcdUser(endUserId)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return err
	}
	request := map[string]interface{}{"Users": []string{endUserId}}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "RemoveUsers", nil, request, false)
	})
	logs.AddDebug("RemoveUsers", response, request)
	if err != nil {
		return err
	}
	if result, ok := response["RemoveUsersResult"].(map[string]interface{}); ok {
		if failedUsers, ok := result["FailedUsers"].([]interface{}); ok {
			for _, item := range failedUsers {
				if failed, ok := item.(map[string]interface{}); ok && fmt.Sprint(failed["EndUserId"]) == endUserId {
					return fmt.Errorf("RemoveUsers failed for %s: %v %v", endUserId, failed["ErrorCode"], failed["ErrorMessage"])
				}
			}
		}
	}
	return nil
}

var AlicloudECDUserMap1 = map[string]string{
	"status":          acctest.CHECKSET,
	"end_user_id":     acctest.CHECKSET,
	"owner_type":      acctest.CHECKSET,
	"real_nick_name":  acctest.CHECKSET,
	"remark":          acctest.CHECKSET,
	"group_id_list.#": acctest.CHECKSET,
}

func ecdUserManageableOrgIdForTest(t *testing.T, client *tfclient.AliyunClient) string {
	t.Helper()
	request := map[string]interface{}{"MaxResults": 100}
	for {
		response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("eds-user", "2021-03-08", "DescribeOrgs", nil, request, false)
		})
		logs.AddDebug("DescribeOrgs", response, request)
		if err != nil {
			t.Fatalf("failed to describe ECD organizations: %s", err)
		}
		orgs, _ := response["Orgs"].([]interface{})
		for _, item := range orgs {
			org, ok := item.(map[string]interface{})
			if ok && fmt.Sprint(org["AccessType"]) == "MANAGEABLE" && fmt.Sprint(org["OrgId"]) != "" {
				return fmt.Sprint(org["OrgId"])
			}
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			t.Fatal("no manageable ECD organization is available for the acceptance test")
		}
		request["NextToken"] = nextToken
	}
}

func createEcdUserOrgForTest(client *tfclient.AliyunClient, parentOrgId, orgName string) (string, error) {
	request := map[string]interface{}{
		"ParentOrgId": parentOrgId,
		"OrgName":     orgName,
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "CreateOrg", nil, request, false)
	})
	logs.AddDebug("CreateOrg", response, request)
	if err != nil {
		return "", err
	}
	orgId, ok := response["OrgId"]
	if !ok || fmt.Sprint(orgId) == "" {
		return "", fmt.Errorf("CreateOrg response missing OrgId: %#v", response)
	}
	return fmt.Sprint(orgId), nil
}

func removeEcdUserOrgForTest(client *tfclient.AliyunClient, orgId string) error {
	request := map[string]interface{}{"OrgId": orgId}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "RemoveOrg", nil, request, false)
	})
	logs.AddDebug("RemoveOrg", response, request)
	return err
}

func createEcdUserGroupForTest(client *tfclient.AliyunClient, groupName string) (string, error) {
	request := map[string]interface{}{
		"GroupName": groupName,
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "CreateGroup", nil, request, false)
	})
	logs.AddDebug("CreateGroup", response, request)
	if err != nil {
		return "", err
	}
	groupId, ok := response["GroupId"]
	if !ok {
		return "", fmt.Errorf("CreateGroup response missing GroupId: %#v", response)
	}
	return fmt.Sprint(groupId), nil
}

func removeEcdUserGroupForTest(client *tfclient.AliyunClient, groupId string) error {
	request := map[string]interface{}{
		"GroupId": groupId,
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "RemoveGroup", nil, request, false)
	})
	logs.AddDebug("RemoveGroup", response, request)
	return err
}

func joinEcdUserGroupForTest(client *tfclient.AliyunClient, groupId, endUserId string) error {
	request := map[string]interface{}{
		"GroupId":    groupId,
		"EndUserIds": []string{endUserId},
	}
	response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("eds-user", "2021-03-08", "UserBatchJoinGroup", nil, request, false)
	})
	logs.AddDebug("UserBatchJoinGroup", response, request)
	return err
}

func ecdUserGroupIdsForTest(t *testing.T, client *tfclient.AliyunClient, endUserId string) []string {
	t.Helper()
	object, err := ecd.NewEdsUserService(client).DescribeEcdUser(endUserId)
	if err != nil {
		t.Fatalf("failed to describe ECD user %s: %s", endUserId, err)
	}
	groups, _ := object["Groups"].([]interface{})
	result := make([]string, 0, len(groups))
	for _, item := range groups {
		if group, ok := item.(map[string]interface{}); ok {
			if id, ok := group["GroupId"]; ok && id != nil {
				result = append(result, fmt.Sprint(id))
			}
		}
	}
	return result
}
