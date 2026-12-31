package cloudsso_test

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	convert "github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudsso"
	sweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func serializeCloudSSOUserAccTest(t *testing.T) {
	t.Helper()
	// The runner shares the compiled test binary across separate case processes.
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(filepath.Join(filepath.Dir(binary), "alicloud-cloud-sso-user-acc.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lock.Close(); err != nil {
			t.Errorf("close CloudSSO user ACC lock: %v", err)
		}
	})
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
}

func testSweepCloudSsoDirectoryUser(region, directoryId string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"",
	}
	action := "ListUsers"
	request := map[string]interface{}{}
	request["DirectoryId"] = directoryId
	request["MaxResults"] = 100

	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
	totalCount, formatErr := convert.FormatInt(response["TotalCounts"])
	if formatErr != nil {
		return formatErr
	}
	if totalCount != 0 && err != nil {
		log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.Users", action, err)
		return nil
	}
	result, _ := resp.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})

		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(item["UserName"].(string)), strings.ToLower(prefix)) {
				skip = false
			}
		}
		if skip {
			log.Printf("[INFO] Skipping Cloud Sso User: %s", item["UserName"].(string))
			continue
		}
		action := "DeleteUser"
		req := map[string]interface{}{
			"UserId":      item["UserId"],
			"DirectoryId": directoryId,
		}
		_, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, req, false)
		if err != nil {
			log.Printf("[ERROR] Failed to delete Cloud Sso User (%s): %s", item["UserName"].(string), err)
		}
		log.Printf("[INFO] Delete Cloud Sso User success: %s ", item["UserName"].(string))
	}
	return nil
}

func TestAccAliCloudCloudSsoUser_basic10696(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id": "${local.directory_id}",
					"user_name":    name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id": acctest.CHECKSET,
						"user_name":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "cloud_sso_user@aliyun.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "cloud_sso_user@aliyun.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"first_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"first_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"last_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"last_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mfa_authentication_settings": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mfa_authentication_settings": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mfa_authentication_settings": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mfa_authentication_settings": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Yourpassword123!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Yourpassword123!",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"generate_random_password": "true",
				}),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                 acctest.REMOVEKEY,
					"generate_random_password": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":                 "",
						"generate_random_password": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"require_password_reset_for_next_login": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"generate_random_password":              "true",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"generate_random_password": acctest.REMOVEKEY,
					"password":                 "Yourpassword456!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"generate_random_password":              "false",
						"password":                              "Yourpassword456!",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                              "Yourpassword789!",
					"require_password_reset_for_next_login": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":                              "Yourpassword789!",
						"require_password_reset_for_next_login": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Enabled",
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"require_password_reset_for_next_login": "true",
				}),
				ExpectError: regexp.MustCompile("requires a new `password` or `generate_random_password = true`"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                              acctest.REMOVEKEY,
					"require_password_reset_for_next_login": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("`password` cannot be removed once set"),
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_basic10696_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"description":                           name,
					"display_name":                          name,
					"email":                                 "cloud_sso_user@aliyun.com",
					"first_name":                            name,
					"last_name":                             name,
					"mfa_authentication_settings":           "Enabled",
					"password":                              "Yourpassword123!",
					"require_password_reset_for_next_login": "true",
					"status":                                "Enabled",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id":                          acctest.CHECKSET,
						"user_name":                             name,
						"description":                           name,
						"display_name":                          name,
						"email":                                 "cloud_sso_user@aliyun.com",
						"first_name":                            name,
						"last_name":                             name,
						"mfa_authentication_settings":           "Enabled",
						"password":                              "Yourpassword123!",
						"require_password_reset_for_next_login": "true",
						"status":                                "Enabled",
						"tags.%":                                "2",
						"tags.Created":                          "TF",
						"tags.For":                              "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "require_password_reset_for_next_login"},
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_completeGenerateRandomPassword10696(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"generate_random_password":              "true",
					"require_password_reset_for_next_login": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id":                          acctest.CHECKSET,
						"user_name":                             name,
						"generate_random_password":              "true",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password", "require_password_reset_for_next_login"},
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_resetPasswordValidation10696(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig("alicloud_cloud_sso_user.default", name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"require_password_reset_for_next_login": "true",
				}),
				ExpectError: regexp.MustCompile("requires a new `password` or `generate_random_password = true`"),
			},
		},
	})
}

func AliCloudCloudSsoUserBasicDependence10696(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}


	resource "alicloud_cloud_sso_directory" "default" {
  		directory_name = var.name
	}

	locals {
  		directory_id = alicloud_cloud_sso_directory.default.id
	}
`, name)
}

var AliCloudCloudSsoUserMap10696 = map[string]string{
	"create_time": acctest.CHECKSET,
	"user_id":     acctest.CHECKSET,
	"status":      acctest.CHECKSET,
}
