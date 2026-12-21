package ram_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	ramsdk "github.com/aliyun/alibaba-cloud-sdk-go/services/ram"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ram"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers("alicloud_ram_role", &resource.Sweeper{
		Name: "alicloud_ram_role",
		F:    testSweepRamRoles,
		// When implemented, these should be removed firstly
		Dependencies: []string{
			"alicloud_fc_service",
		},
	})
}

func testSweepRamRoles(region string) error {
	rawClient, err := ramTestClientForRegion(region)
	if err != nil {
		return errs.WrapError(err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf-example",
		"tf_example",
		"terraform-example",
		"scene-testing-",
	}
	request := ramsdk.CreateListRolesRequest()
	for {
		raw, err := client.WithRamClient(func(ramClient *ramsdk.Client) (interface{}, error) {
			return ramClient.ListRoles(request)
		})
		if err != nil {
			return errs.WrapError(err)
		}
		resp, _ := raw.(*ramsdk.ListRolesResponse)
		if len(resp.Roles.Role) < 1 {
			break
		}
		request.Marker = resp.Marker

		sweeped := false

		for _, v := range resp.Roles.Role {
			name := v.RoleName
			id := v.RoleId
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Ram Role: %s (%s)", name, id)
				continue
			}
			sweeped = true

			log.Printf("[INFO] Detaching Ram Role: %s (%s) policies.", name, id)
			raw, err := client.WithRamClient(func(ramClient *ramsdk.Client) (interface{}, error) {
				request := ramsdk.CreateListPoliciesForRoleRequest()
				request.RoleName = name
				return ramClient.ListPoliciesForRole(request)
			})
			resp, _ := raw.(*ramsdk.ListPoliciesForRoleResponse)
			if err != nil {
				log.Printf("[ERROR] Failed to list Ram Role (%s (%s)) policies: %s", name, id, err)
			} else if len(resp.Policies.Policy) > 0 {
				for _, v := range resp.Policies.Policy {
					_, err := client.WithRamClient(func(ramClient *ramsdk.Client) (interface{}, error) {
						request := ramsdk.CreateDetachPolicyFromRoleRequest()
						request.PolicyName = v.PolicyName
						request.RoleName = name
						request.PolicyType = v.PolicyType
						return ramClient.DetachPolicyFromRole(request)
					})
					if err != nil && !errs.IsExpectedErrors(err, []string{"EntityNotExist"}) {
						log.Printf("[ERROR] Failed detach Policy %s: %#v", v.PolicyName, err)
					}
				}
			}

			log.Printf("[INFO] Deleting Ram Role: %s (%s)", name, id)
			request := ramsdk.CreateDeleteRoleRequest()
			request.RoleName = name

			_, err = client.WithRamClient(func(ramClient *ramsdk.Client) (interface{}, error) {
				return ramClient.DeleteRole(request)
			})
			if err != nil {
				log.Printf("[ERROR] Failed to delete Ram Role (%s (%s)): %s", name, id, err)
			}
		}
		if sweeped {
			time.Sleep(5 * time.Second)
		}
	}
	return nil
}

// Test Ram Role. >>> Resource test cases, automatically generated.
// Case  Role测试增加tag测试 5886
func TestAccAliCloudRamRole_basic5886(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":                   name,
					"assume_role_policy_document": `{\"Statement\": [{\"Action\": \"sts:AssumeRole\",\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":                   name,
						"assume_role_policy_document": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"assume_role_policy_document": `{\"Statement\": [{\"Action\": [\"sts:AssumeRole\",\"sts:SetSourceIdentity\"],\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"apigateway.aliyuncs.com\",\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"assume_role_policy_document": acctest.CHECKSET,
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
					"max_session_duration": "6000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_session_duration": "6000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_console_login": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_console_login": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_console_login": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_console_login": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force"},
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
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

func TestAccAliCloudRamRole_basic5886_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":                   name,
					"assume_role_policy_document": `{\"Statement\": [{\"Action\": [\"sts:AssumeRole\",\"sts:SetSourceIdentity\"],\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"apigateway.aliyuncs.com\",\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
					"description":                 name,
					"max_session_duration":        "6000",
					"allow_console_login":         "true",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":                   name,
						"assume_role_policy_document": acctest.CHECKSET,
						"description":                 name,
						"max_session_duration":        "6000",
						"allow_console_login":         "true",
						"tags.%":                      "2",
						"tags.Created":                "TF",
						"tags.For":                    "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

// Case  Role适配废弃字段name, document
func TestAccAliCloudRamRole_basic5888(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":     name,
					"document": `{\"Statement\": [{\"Action\": \"sts:AssumeRole\",\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":     name,
						"document": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"document": `{\"Statement\": [{\"Action\": \"sts:AssumeRole\",\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"apigateway.aliyuncs.com\",\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"document": acctest.CHECKSET,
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
					"max_session_duration": "6000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_session_duration": "6000",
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
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

func TestAccAliCloudRamRole_basic5888_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                 name,
					"document":             `{\"Statement\": [{\"Action\": \"sts:AssumeRole\",\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
					"description":          name,
					"max_session_duration": "6000",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 name,
						"document":             acctest.CHECKSET,
						"description":          name,
						"max_session_duration": "6000",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

// Case  Role适配废弃字段name, version, services
func TestAccAliCloudRamRole_basic5890(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":     name,
					"version":  "1",
					"services": []string{"ecs.aliyuncs.com"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":       name,
						"version":    "1",
						"services.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"services": []string{"ecs.aliyuncs.com", "apigateway.aliyuncs.com"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"services.#": "2",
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
					"max_session_duration": "6000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_session_duration": "6000",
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
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

func TestAccAliCloudRamRole_basic5890_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                 name,
					"version":              "1",
					"services":             []string{"ecs.aliyuncs.com"},
					"description":          name,
					"max_session_duration": "6000",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 name,
						"version":              "1",
						"services.#":           "1",
						"description":          name,
						"max_session_duration": "6000",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force"},
			},
		},
	})
}

func TestAccAliCloudRamRole_multi(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_role.default.5"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRamRoleMap5886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamRole")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRamRoleBasicDependence5886)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":                       "6",
					"role_name":                   name + "-${count.index}",
					"assume_role_policy_document": `{\"Statement\": [{\"Action\": \"sts:AssumeRole\",\"Effect\": \"Allow\",\"Principal\": {\"Service\": [\"ecs.aliyuncs.com\"]}}],\"Version\": \"1\"}`,
					"description":                 name + "-${count.index}",
					"max_session_duration":        "6000",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":                   name + fmt.Sprint(-5),
						"assume_role_policy_document": acctest.CHECKSET,
						"description":                 name + fmt.Sprint(-5),
						"max_session_duration":        "6000",
						"tags.%":                      "2",
						"tags.Created":                "TF",
						"tags.For":                    "Test",
					}),
				),
			},
		},
	})
}

var AliCloudRamRoleMap5886 = map[string]string{
	"arn":         acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"role_id":     acctest.CHECKSET,
}

func AliCloudRamRoleBasicDependence5886(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

const ramRoleUnitPolicyDocument = `{"Statement":[{"Action":"sts:AssumeRole","Effect":"Allow","Principal":{"Service":["ecs.aliyuncs.com"]}}],"Version":"1"}`

// TestUnitAliCloudRamRoleAllowConsoleLoginRequest verifies the presence-sensitive
// Create/Update branches of allow_console_login against the actual RPC request form.
func TestUnitAliCloudRamRoleAllowConsoleLoginRequest(t *testing.T) {
	for _, tc := range []struct {
		name        string
		allow       *bool
		wantPresent bool
		wantValue   string
	}{
		{name: "omitted argument keeps the parameter out of the create request"},
		{name: "explicit false is sent in the create request", allow: ramRoleUnitBoolPtr(false), wantPresent: true, wantValue: "false"},
		{name: "explicit true is sent in the create request", allow: ramRoleUnitBoolPtr(true), wantPresent: true, wantValue: "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			var createForm map[string][]string
			allowValue := "false"
			if tc.allow != nil && *tc.allow {
				allowValue = "true"
			}
			client := ramRoleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "CreateRole":
					createCalls++
					createForm = ramRoleUnitFormCopy(r.Form)
					ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"RequestId": "mock",
						"Role":      ramRoleUnitRoleObject(allowValue, "unit-test"),
					})
				case "GetRole":
					ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"RequestId": "mock",
						"Role":      ramRoleUnitRoleObject(allowValue, "unit-test"),
					})
				case "ListTagResources":
					ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock", "TagResources": []interface{}{}})
				default:
					t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
					ramRoleUnitWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
				}
			})
			r := ramRoleUnitResource(t)
			config := ramRoleUnitConfig(tc.allow)
			diff, err := r.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = ramRoleUnitRawConfigValue(r, config)
			state, diags := r.Apply(context.Background(), nil, diff, client)
			if diags.HasError() {
				t.Fatalf("Apply diagnostics = %v", diags)
			}
			if createCalls != 1 {
				t.Fatalf("Create calls = %d, want 1", createCalls)
			}
			values, present := createForm["AllowConsoleLogin"]
			if present != tc.wantPresent {
				t.Fatalf("Create AllowConsoleLogin present = %v (%q), want %v", present, values, tc.wantPresent)
			}
			if tc.wantPresent && (len(values) != 1 || values[0] != tc.wantValue) {
				t.Fatalf("Create AllowConsoleLogin = %q, want %q", values, tc.wantValue)
			}
			if got := state.Attributes["allow_console_login"]; got != allowValue {
				t.Fatalf("State allow_console_login = %q, want %q", got, allowValue)
			}
		})
	}

	t.Run("updating another field never sends NewAllowConsoleLogin", func(t *testing.T) {
		updateCalls := 0
		var updateForm map[string][]string
		description := "unit-test"
		client := ramRoleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse RPC request: %v", err)
				return
			}
			switch r.Form.Get("Action") {
			case "UpdateRole":
				updateCalls++
				updateForm = ramRoleUnitFormCopy(r.Form)
				description = "unit-test-updated"
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock"})
			case "GetRole":
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{
					"RequestId": "mock",
					"Role":      ramRoleUnitRoleObject("false", description),
				})
			case "ListTagResources":
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock", "TagResources": []interface{}{}})
			default:
				t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
				ramRoleUnitWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			}
		})
		r := ramRoleUnitResource(t)
		oldConfig := ramRoleUnitConfig(nil)
		oldState := ramRoleUnitState(t, r, oldConfig, "tfaccram-unit")
		newConfig := ramRoleUnitConfig(nil)
		newConfig["description"] = "unit-test-updated"
		diff, err := r.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
		if err != nil {
			t.Fatal(err)
		}
		diff.RawConfig = ramRoleUnitRawConfigValue(r, newConfig)
		state, diags := r.Apply(context.Background(), oldState, diff, client)
		if diags.HasError() {
			t.Fatalf("Apply diagnostics = %v", diags)
		}
		if updateCalls != 1 {
			t.Fatalf("UpdateRole calls = %d, want 1", updateCalls)
		}
		if values, present := updateForm["NewAllowConsoleLogin"]; present {
			t.Fatalf("UpdateRole NewAllowConsoleLogin = %q, want the parameter omitted", values)
		}
		if values, present := updateForm["NewDescription"]; !present || len(values) != 1 || values[0] != "unit-test-updated" {
			t.Fatalf("UpdateRole NewDescription = %q (present=%v), want %q", values, present, "unit-test-updated")
		}
		if got := state.Attributes["description"]; got != "unit-test-updated" {
			t.Fatalf("State description = %q, want %q", got, "unit-test-updated")
		}
	})

	t.Run("removing a configured value preserves the server value", func(t *testing.T) {
		updateCalls := 0
		client := ramRoleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse RPC request: %v", err)
				return
			}
			switch r.Form.Get("Action") {
			case "UpdateRole":
				updateCalls++
				if values, present := r.Form["NewAllowConsoleLogin"]; present {
					t.Errorf("UpdateRole NewAllowConsoleLogin = %q, want the parameter omitted on removal", values)
				}
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock"})
			case "GetRole":
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{
					"RequestId": "mock",
					"Role":      ramRoleUnitRoleObject("true", "unit-test"),
				})
			case "ListTagResources":
				ramRoleUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock", "TagResources": []interface{}{}})
			default:
				t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
				ramRoleUnitWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			}
		})
		r := ramRoleUnitResource(t)
		oldConfig := ramRoleUnitConfig(ramRoleUnitBoolPtr(true))
		oldState := ramRoleUnitState(t, r, oldConfig, "tfaccram-unit")
		newConfig := ramRoleUnitConfig(nil)
		diff, err := r.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || diff.Empty() {
			// Optional+Computed keeps the prior value, so removing the argument plans no change.
			if updateCalls != 0 {
				t.Fatalf("UpdateRole calls = %d, want 0 after removing the argument", updateCalls)
			}
			if got := oldState.Attributes["allow_console_login"]; got != "true" {
				t.Fatalf("Prior state allow_console_login = %q, want the preserved server value %q", got, "true")
			}
			return
		}
		diff.RawConfig = ramRoleUnitRawConfigValue(r, newConfig)
		state, diags := r.Apply(context.Background(), oldState, diff, client)
		if diags.HasError() {
			t.Fatalf("Apply diagnostics = %v", diags)
		}
		if updateCalls != 0 {
			t.Fatalf("UpdateRole calls = %d, want 0 after removing the argument", updateCalls)
		}
		if got := state.Attributes["allow_console_login"]; got != "true" {
			t.Fatalf("State allow_console_login = %q, want the preserved server value %q", got, "true")
		}
	})
}

func ramRoleUnitBoolPtr(value bool) *bool {
	return &value
}

func ramRoleUnitConfig(allow *bool) map[string]interface{} {
	config := map[string]interface{}{
		"role_name":                   "tfaccram-unit",
		"assume_role_policy_document": ramRoleUnitPolicyDocument,
		"description":                 "unit-test",
		"max_session_duration":        3600,
	}
	if allow != nil {
		config["allow_console_login"] = *allow
	}
	return config
}

func ramRoleUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range ram.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_ram_role" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_ram_role is not registered")
	return nil
}

func ramRoleUnitRoleObject(allow, description string) map[string]interface{} {
	return map[string]interface{}{
		"RoleName":                 "tfaccram-unit",
		"Arn":                      "acs:ram::1234567890:role/tfaccram-unit",
		"Description":              description,
		"MaxSessionDuration":       3600,
		"AllowConsoleLogin":        allow == "true",
		"AssumeRolePolicyDocument": ramRoleUnitPolicyDocument,
		"RoleId":                   "role-unit",
		"CreateDate":               "2026-12-05T00:00:00Z",
	}
}

func ramRoleUnitState(t *testing.T, r *schema.Resource, config map[string]interface{}, id string) *sdktf.InstanceState {
	t.Helper()
	data := schema.TestResourceDataRaw(t, r.Schema, config)
	data.SetId(id)
	state := data.State()
	state.RawConfig = ramRoleUnitRawConfigValue(r, config)
	state.RawState = ramRoleUnitRawStateValue(r, config, id)
	return state
}

func ramRoleUnitRawConfigValue(r *schema.Resource, config map[string]interface{}) cty.Value {
	return cty.ObjectVal(ramRoleUnitValues(r, config))
}

func ramRoleUnitRawStateValue(r *schema.Resource, config map[string]interface{}, id string) cty.Value {
	values := ramRoleUnitValues(r, config)
	values["id"] = cty.StringVal(id)
	return cty.ObjectVal(values)
}

func ramRoleUnitValues(r *schema.Resource, config map[string]interface{}) map[string]cty.Value {
	implied := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value)
	for name, attrType := range implied.AttributeTypes() {
		raw, ok := config[name]
		switch {
		case !ok:
			values[name] = cty.NullVal(attrType)
		case attrType.Equals(cty.String):
			values[name] = cty.StringVal(raw.(string))
		case attrType.Equals(cty.Bool):
			values[name] = cty.BoolVal(raw.(bool))
		case attrType.Equals(cty.Number):
			values[name] = cty.NumberIntVal(int64(raw.(int)))
		default:
			values[name] = cty.NullVal(attrType)
		}
	}
	return values
}

func ramRoleUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("ram", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	config := &tfconfig.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	aliyunClient, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return aliyunClient
}

func ramRoleUnitWriteJSON(t *testing.T, w http.ResponseWriter, status int, response map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Errorf("write RPC response: %v", err)
	}
}

func ramRoleUnitFormCopy(form url.Values) map[string][]string {
	copied := make(map[string][]string, len(form))
	for key, values := range form {
		copied[key] = append([]string(nil), values...)
	}
	return copied
}
