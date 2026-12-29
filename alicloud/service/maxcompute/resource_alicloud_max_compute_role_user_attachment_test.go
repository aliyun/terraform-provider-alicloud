package maxcompute_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/maxcompute"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test MaxCompute RoleUserAttachment. >>> Resource test cases, automatically generated.
// Case RoleUserAttachment_terraform测试(RamRole) 9962
func TestAccAliCloudMaxComputeRoleUserAttachment_basic9962(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMaxComputeRoleUserAttachmentMap9962)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeRoleUserAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	ramRoleName := strings.ReplaceAll(name, "_", "-")
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMaxComputeRoleUserAttachmentBasicDependence9962)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)

	var tenantAccountID, tenantAccountName string
	t.Cleanup(func() {
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		err := cleanupMaxComputeTenantUser(tenantAccountName, tenantAccountID,
			func(accountName string) (string, error) {
				return findMaxComputeTenantUser(aliyunClient, accountName)
			},
			func(accountID string) error {
				return removeMaxComputeTenantUser(aliyunClient, accountID)
			})
		if err != nil {
			t.Errorf("clean up MaxCompute tenant user %s (%s): %v", tenantAccountName, tenantAccountID, err)
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: AlicloudMaxComputeRoleUserAttachmentBasicDependence9962(name),
			},
			{
				PreConfig: func() {
					aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
					service := maxcompute.NewMaxComputeServiceV2(aliyunClient)
					project, err := service.DescribeMaxComputeProject(name)
					if err != nil {
						t.Fatalf("describe project %s for RamRole fixture: %v", name, err)
					}
					tenantAccountName = fmt.Sprintf("RAM$%s:role/%s", strings.TrimPrefix(fmt.Sprint(project["owner"]), "ALIYUN$"), ramRoleName)
					tenantAccountID, err = addMaxComputeTenantUser(aliyunClient, tenantAccountName)
					if err != nil {
						t.Fatalf("register MaxCompute tenant user %s: %v", tenantAccountName, err)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"role_name":    "${alicloud_max_compute_role.default.role_name}",
					"user":         "${local.user}",
					"project_name": "${alicloud_maxcompute_project.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":    acctest.CHECKSET,
						"user":         acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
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
				Config: AlicloudMaxComputeRoleUserAttachmentBasicDependence9962(name),
			},
			{
				PreConfig: func() {
					if tenantAccountID == "" {
						return
					}
					if err := removeMaxComputeTenantUser(acctest.Provider.Meta().(*client.AliyunClient), tenantAccountID); err != nil {
						t.Fatalf("remove MaxCompute tenant user %s before destroying the RAM role: %v", tenantAccountID, err)
					}
					tenantAccountID = ""
				},
				Config: AlicloudMaxComputeRoleUserAttachmentBasicDependence9962(name),
			},
		},
	})
}

var AlicloudMaxComputeRoleUserAttachmentMap9962 = map[string]string{}

func AlicloudMaxComputeRoleUserAttachmentBasicDependence9962(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

resource "alicloud_ram_role" "default" {
  name     = replace(var.name, "_", "-")
  document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": ["ecs.aliyuncs.com"]
      }
    }
  ],
  "Version": "1"
}
EOF
  force    = true
}

locals {
  user = format("RAM$%%s:role/%%s", local.account_alias, alicloud_ram_role.default.name)
}
`, name, maxComputeRoleUserAttachmentProjectAndRoleDependence)
}

// Case RoleUserAttachment_terraform测试(RamUser) 9961
func TestAccAliCloudMaxComputeRoleUserAttachment_basic9961(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMaxComputeRoleUserAttachmentMap9961)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeRoleUserAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMaxComputeRoleUserAttachmentBasicDependence9961)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":    "${alicloud_max_compute_role.default.role_name}",
					"user":         "${local.user}",
					"project_name": "${alicloud_maxcompute_project.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":    acctest.CHECKSET,
						"user":         acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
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

var AlicloudMaxComputeRoleUserAttachmentMap9961 = map[string]string{}

func AlicloudMaxComputeRoleUserAttachmentBasicDependence9961(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

resource "alicloud_ram_user" "default" {
  name = var.name
}

locals {
  user = format("RAM$%%s:%%s", local.account_alias, alicloud_ram_user.default.name)
}
`, name, maxComputeRoleUserAttachmentProjectAndRoleDependence)
}

// Case RoleUserAttachment_terraform测试(adminRole) 9966
func TestAccAliCloudMaxComputeRoleUserAttachment_basic9966(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMaxComputeRoleUserAttachmentMap9966)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeRoleUserAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMaxComputeRoleUserAttachmentBasicDependence9966)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":    "admin",
					"user":         "${local.user}",
					"project_name": "${alicloud_maxcompute_project.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":    "admin",
						"user":         acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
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

var AlicloudMaxComputeRoleUserAttachmentMap9966 = map[string]string{}

func AlicloudMaxComputeRoleUserAttachmentBasicDependence9966(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

resource "alicloud_ram_user" "default" {
  name = var.name
}

locals {
  user = format("RAM$%%s:%%s", local.account_alias, alicloud_ram_user.default.name)
}
`, name, maxComputeRoleUserAttachmentProjectDependence)
}

// Case RoleUserAttachment_terraform测试(super_administratorRole) 9967
func TestAccAliCloudMaxComputeRoleUserAttachment_basic9967(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMaxComputeRoleUserAttachmentMap9967)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeRoleUserAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMaxComputeRoleUserAttachmentBasicDependence9967)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":    "${alicloud_max_compute_role.default.role_name}",
					"user":         "${local.user}",
					"project_name": "${alicloud_maxcompute_project.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":    acctest.CHECKSET,
						"user":         acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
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

var AlicloudMaxComputeRoleUserAttachmentMap9967 = map[string]string{}

func AlicloudMaxComputeRoleUserAttachmentBasicDependence9967(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

resource "alicloud_ram_user" "default" {
  name = var.name
}

locals {
  user = format("RAM$%%s:%%s", local.account_alias, alicloud_ram_user.default.name)
}
`, name, maxComputeRoleUserAttachmentProjectAndRoleDependence)
}

// Case RoleUserAttachment_terraform测试(AliyunUser) 9960
func TestAccAliCloudMaxComputeRoleUserAttachment_basic9960(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMaxComputeRoleUserAttachmentMap9960)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeRoleUserAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	name := fmt.Sprintf("tf_testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMaxComputeRoleUserAttachmentBasicDependence9960)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name":    "${alicloud_max_compute_role.default.role_name}",
					"user":         "${local.user}",
					"project_name": "${alicloud_maxcompute_project.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name":    acctest.CHECKSET,
						"user":         acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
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

var AlicloudMaxComputeRoleUserAttachmentMap9960 = map[string]string{}

func AlicloudMaxComputeRoleUserAttachmentBasicDependence9960(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "account_name" {
  default = "openapiautomation_testcloud_com"
}

%s

locals {
  user = format("ALIYUN$%%s", var.account_name)
}
`, name, maxComputeRoleUserAttachmentProjectAndRoleDependence)
}

const maxComputeRoleUserAttachmentProjectDependence = `
resource "alicloud_maxcompute_project" "default" {
  default_quota = "默认后付费Quota"
  project_name  = var.name
  comment       = var.name
  product_type  = "PayAsYouGo"
}

locals {
  account_alias = trimprefix(alicloud_maxcompute_project.default.owner, "ALIYUN$")
}
`

const maxComputeRoleUserAttachmentProjectAndRoleDependence = maxComputeRoleUserAttachmentProjectDependence + `
resource "alicloud_max_compute_role" "default" {
  project_name = alicloud_maxcompute_project.default.id
  role_name    = "role_project_admin"
  type         = "admin"
  policy       = jsonencode({
    Statement = [{
      Action   = ["odps:*"]
      Effect   = "Allow"
      Resource = ["acs:odps:*:projects/project_name/authorization/roles", "acs:odps:*:projects/project_name/authorization/roles/*/*"]
    }]
    Version = "1"
  })
}
`

// Case RoleUserAttachment_集合Read目标身份与反例(R7.16).
// Two attachments share one project role. The target identity must be
// distinguished from the other member, and removing one attachment must not
// report the other one as gone or keep the removed target in state.
func TestAccAliCloudMaxComputeRoleUserAttachment_completeIdentity(t *testing.T) {
	resourceId := "alicloud_max_compute_role_user_attachment.default"
	otherResourceId := "alicloud_max_compute_role_user_attachment.other"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	var defaultAttachmentId, otherAttachmentId string

	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRoleUserAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccMaxComputeRoleUserAttachmentIdentityConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					checkRoleUserAttachmentIdentity(resourceId),
					checkRoleUserAttachmentIdentity(otherResourceId),
					checkRoleUserAttachmentDistinct(resourceId, otherResourceId),
					resource.TestCheckResourceAttr(resourceId, "role_name", "role_project_admin"),
					resource.TestCheckResourceAttr(resourceId, "project_name", name),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						defaultAttachmentId = value
						return nil
					}),
					resource.TestCheckResourceAttrWith(otherResourceId, "id", func(value string) error {
						otherAttachmentId = value
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      otherResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccMaxComputeRoleUserAttachmentIdentityConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					checkRoleUserAttachmentIdentity(resourceId),
					checkRoleUserAttachmentExists(&defaultAttachmentId),
					checkRoleUserAttachmentGone(&otherAttachmentId),
				),
			},
		},
	})
}

func testAccMaxComputeRoleUserAttachmentIdentityConfig(name string, withOther bool) string {
	other := ""
	if withOther {
		other = `
resource "alicloud_max_compute_role_user_attachment" "other" {
  project_name = alicloud_maxcompute_project.default.id
  role_name    = alicloud_max_compute_role.default.role_name
  user         = local.user_two
}
`
	}
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

resource "alicloud_ram_user" "one" {
  name = "${var.name}a"
}

resource "alicloud_ram_user" "two" {
  name = "${var.name}b"
}

locals {
  user_one = format("RAM$%%s:%%s", local.account_alias, alicloud_ram_user.one.name)
  user_two = format("RAM$%%s:%%s", local.account_alias, alicloud_ram_user.two.name)
}

resource "alicloud_max_compute_role_user_attachment" "default" {
  project_name = alicloud_maxcompute_project.default.id
  role_name    = alicloud_max_compute_role.default.role_name
  user         = local.user_one
}
%s
`, name, maxComputeRoleUserAttachmentProjectAndRoleDependence, other)
}

func checkRoleUserAttachmentIdentity(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		parts := strings.Split(rs.Primary.ID, "&")
		if len(parts) != 3 {
			return fmt.Errorf("unexpected resource id %q for %s", rs.Primary.ID, resourceId)
		}
		if got := rs.Primary.Attributes["user"]; got != parts[2] {
			return fmt.Errorf("state user %q does not match id user %q for %s", got, parts[2], resourceId)
		}
		service := maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeMaxComputeRoleUserAttachment(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describe role user attachment %s: %v", rs.Primary.ID, err)
		}
		if fmt.Sprint(object["name"]) != parts[2] {
			return fmt.Errorf("describe returned member %q for target %q", object["name"], parts[2])
		}
		return nil
	}
}

func checkRoleUserAttachmentDistinct(resourceId, otherResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		first, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		second, ok := s.RootModule().Resources[otherResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", otherResourceId)
		}
		if first.Primary.Attributes["user"] == second.Primary.Attributes["user"] {
			return fmt.Errorf("expected distinct members, both are %q", first.Primary.Attributes["user"])
		}
		return nil
	}
}

func checkRoleUserAttachmentExists(id *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("role user attachment id was not captured")
		}
		service := maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		if _, err := service.DescribeMaxComputeRoleUserAttachment(*id); err != nil {
			return fmt.Errorf("expected role user attachment %s to exist, got %v", *id, err)
		}
		return nil
	}
}

func checkRoleUserAttachmentGone(id *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("role user attachment id was not captured")
		}
		service := maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		_, err := service.DescribeMaxComputeRoleUserAttachment(*id)
		if err == nil {
			return fmt.Errorf("expected role user attachment %s to be gone, but it still exists", *id)
		}
		if !isMaxComputeRoleUserAttachmentParentGoneError(err) {
			return fmt.Errorf("expected NotFound for role user attachment %s, got %v", *id, err)
		}
		return nil
	}
}

func isMaxComputeRoleUserAttachmentParentGoneError(err error) bool {
	for err != nil {
		if errs.IsProviderNotFound(err) || errs.IsTypedNotFound(err) {
			return true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
			continue
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
			continue
		}
		var sdkErr *tea.SDKError
		if !errors.As(err, &sdkErr) || sdkErr == nil {
			return false
		}
		message := strings.TrimSpace(tea.StringValue(sdkErr.Message))
		parentProjectGone := message == "Invalid project" ||
			(strings.Contains(message, "ODPS-0420061") && strings.Contains(message, "Invalid project: "))
		return tea.IntValue(sdkErr.StatusCode) == 400 &&
			tea.StringValue(sdkErr.Code) == "ILLEGAL_ARGUMENT" && parentProjectGone
	}
	return false
}

// checkRoleUserAttachmentDestroy accepts only target absence or the verified parent-project deletion error.
func checkRoleUserAttachmentDestroy(s *terraform.State) error {
	service := maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_max_compute_role_user_attachment" {
			continue
		}
		_, err := service.DescribeMaxComputeRoleUserAttachment(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("role user attachment %s still exists", rs.Primary.ID)
		}
		if isMaxComputeRoleUserAttachmentParentGoneError(err) {
			continue
		}
		return errs.WrapError(err)
	}
	return nil
}

func addMaxComputeTenantUser(aliyunClient *client.AliyunClient, accountName string) (string, error) {
	body := map[string]interface{}{
		"users": []map[string]interface{}{
			{"accountName": accountName, "roles": []string{"admin"}},
		},
	}
	if _, err := aliyunClient.RoaPost("MaxCompute", "2022-01-04", "/api/v1/tenants/users", map[string]*string{}, nil, body, true); err != nil {
		return "", err
	}
	for i := 0; i < 20; i++ {
		accountID, err := findMaxComputeTenantUser(aliyunClient, accountName)
		if err != nil {
			return "", err
		}
		if accountID != "" {
			return accountID, nil
		}
		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("tenant user %s not visible after registration", accountName)
}

type maxComputeTenantUser struct {
	accountID   string
	accountName string
}

func parseMaxComputeTenantUsers(response map[string]interface{}) ([]maxComputeTenantUser, error) {
	data, ok := response["data"].(map[string]interface{})
	if !ok || data == nil {
		return nil, fmt.Errorf("tenant user list response has no valid data object")
	}
	rawUsers, ok := data["users"]
	if !ok {
		return nil, fmt.Errorf("tenant user list response has no users field")
	}
	users, ok := rawUsers.([]interface{})
	if !ok {
		return nil, fmt.Errorf("tenant user list response users is %T, not an array", rawUsers)
	}
	result := make([]maxComputeTenantUser, 0, len(users))
	for i, raw := range users {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			return nil, fmt.Errorf("tenant user list element %d is %T, not an object", i, raw)
		}
		accountID, idOK := item["accountId"].(string)
		accountName, nameOK := item["accountName"].(string)
		if !idOK || accountID == "" || !nameOK || accountName == "" {
			return nil, fmt.Errorf("tenant user list element %d has no valid accountId or accountName", i)
		}
		result = append(result, maxComputeTenantUser{accountID: accountID, accountName: accountName})
	}
	return result, nil
}

func findMaxComputeTenantUser(aliyunClient *client.AliyunClient, accountName string) (string, error) {
	response, err := aliyunClient.RoaGet("MaxCompute", "2022-01-04", "/api/v1/tenants/users", map[string]*string{}, nil, nil)
	if err != nil {
		return "", err
	}
	users, err := parseMaxComputeTenantUsers(response)
	if err != nil {
		return "", err
	}
	for _, item := range users {
		if item.accountName == accountName {
			return item.accountID, nil
		}
	}
	return "", nil
}

func removeMaxComputeTenantUser(aliyunClient *client.AliyunClient, accountID string) error {
	body := map[string]interface{}{
		"users": []string{accountID},
	}
	if _, err := aliyunClient.RoaPut("MaxCompute", "2022-01-04", "/api/v1/tenants/users", map[string]*string{}, nil, body, true); err != nil {
		response, listErr := aliyunClient.RoaGet("MaxCompute", "2022-01-04", "/api/v1/tenants/users", map[string]*string{}, nil, nil)
		if listErr == nil {
			users, parseErr := parseMaxComputeTenantUsers(response)
			if parseErr != nil {
				return fmt.Errorf("verify tenant user %s removal after error %v: %w", accountID, err, parseErr)
			}
			found := false
			for _, item := range users {
				if item.accountID == accountID {
					found = true
					break
				}
			}
			if !found {
				return nil
			}
		}
		return err
	}
	return nil
}

func cleanupMaxComputeTenantUser(accountName, accountID string, find func(string) (string, error), remove func(string) error) error {
	if accountID != "" {
		return remove(accountID)
	}
	if accountName == "" {
		return nil
	}
	resolvedID, err := find(accountName)
	if err != nil {
		return fmt.Errorf("find tenant user %s for cleanup: %w", accountName, err)
	}
	if resolvedID == "" {
		return nil
	}
	if err := remove(resolvedID); err != nil {
		return fmt.Errorf("remove tenant user %s (%s): %w", accountName, resolvedID, err)
	}
	return nil
}

func TestUnitCleanupMaxComputeTenantUser(t *testing.T) {
	cases := []struct {
		name        string
		accountName string
		accountID   string
		foundID     string
		findErr     error
		removeErr   error
		wantLookup  bool
		wantRemoved string
		wantErr     bool
	}{
		{name: "known_id_removes_directly", accountName: "RAM$role", accountID: "id-1", wantRemoved: "id-1"},
		{name: "unknown_write_result_recovers_id_by_name", accountName: "RAM$role", foundID: "id-2", wantLookup: true, wantRemoved: "id-2"},
		{name: "valid_absence_needs_no_remove", accountName: "RAM$role", wantLookup: true},
		{name: "lookup_failure_is_not_cleanup_success", accountName: "RAM$role", findErr: errors.New("list failed"), wantLookup: true, wantErr: true},
		{name: "remove_failure_is_returned", accountName: "RAM$role", foundID: "id-3", removeErr: errors.New("remove failed"), wantLookup: true, wantRemoved: "id-3", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lookupCalls := 0
			removedID := ""
			err := cleanupMaxComputeTenantUser(tc.accountName, tc.accountID,
				func(accountName string) (string, error) {
					lookupCalls++
					if accountName != tc.accountName {
						t.Fatalf("lookup accountName = %q, want %q", accountName, tc.accountName)
					}
					return tc.foundID, tc.findErr
				},
				func(accountID string) error {
					removedID = accountID
					return tc.removeErr
				})
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if (lookupCalls > 0) != tc.wantLookup {
				t.Fatalf("lookup calls = %d, wantLookup %v", lookupCalls, tc.wantLookup)
			}
			if removedID != tc.wantRemoved {
				t.Fatalf("removed ID = %q, want %q", removedID, tc.wantRemoved)
			}
		})
	}
}

func TestUnitParseMaxComputeTenantUsers(t *testing.T) {
	validUser := map[string]interface{}{"accountId": "id-1", "accountName": "RAM$role"}
	cases := []struct {
		name     string
		response map[string]interface{}
		wantSize int
		wantErr  bool
	}{
		{name: "valid_user", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{validUser}}}, wantSize: 1},
		{name: "valid_empty_list", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{}}}},
		{name: "missing_data", response: map[string]interface{}{}, wantErr: true},
		{name: "wrong_data_type", response: map[string]interface{}{"data": "invalid"}, wantErr: true},
		{name: "missing_users", response: map[string]interface{}{"data": map[string]interface{}{}}, wantErr: true},
		{name: "wrong_users_type", response: map[string]interface{}{"data": map[string]interface{}{"users": "invalid"}}, wantErr: true},
		{name: "wrong_element_type", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{"invalid"}}}, wantErr: true},
		{name: "missing_account_id", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{map[string]interface{}{"accountName": "RAM$role"}}}}, wantErr: true},
		{name: "nil_account_id", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{map[string]interface{}{"accountId": nil, "accountName": "RAM$role"}}}}, wantErr: true},
		{name: "empty_account_id", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{map[string]interface{}{"accountId": "", "accountName": "RAM$role"}}}}, wantErr: true},
		{name: "missing_account_name", response: map[string]interface{}{"data": map[string]interface{}{"users": []interface{}{map[string]interface{}{"accountId": "id-1"}}}}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			users, err := parseMaxComputeTenantUsers(tc.response)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if len(users) != tc.wantSize {
				t.Fatalf("users length = %d, want %d", len(users), tc.wantSize)
			}
			if tc.wantSize == 1 && (users[0].accountID != "id-1" || users[0].accountName != "RAM$role") {
				t.Fatalf("unexpected user: %#v", users[0])
			}
		})
	}
}

func TestUnitIsMaxComputeRoleUserAttachmentParentGoneError(t *testing.T) {
	projectGone := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("Invalid project")}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "verified_parent_project_deletion_window", err: projectGone, want: true},
		{name: "observed_parent_project_deletion_message", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("code: 400, ODPS-0420061: Invalid parameter in HTTP request - Invalid project: tf_testacc123")}, want: true},
		{name: "wrapped_parent_project_deletion_window", err: fmt.Errorf("describe: %w", projectGone), want: true},
		{name: "production_wrapped_parent_project_deletion_window", err: errs.WrapErrorf(projectGone, errs.DefaultErrorMsg, "p&r&u", "/api/v1/projects/p/roles/r/users", errs.AlibabaCloudSdkGoERROR), want: true},
		{name: "provider_not_found", err: errs.WrapErrorf(errs.NotFoundErr("RoleUserAttachment", "p&r&u"), errs.NotFoundMsg, map[string]interface{}{}), want: true},
		{name: "standard_not_found", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("role does not exist")}, want: true},
		{name: "same_message_with_other_code", err: &tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("RESOURCE_CONFLICT"), Message: tea.String("Invalid project")}, want: false},
		{name: "same_code_with_other_project_error", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("Invalid project identifier")}, want: false},
		{name: "project_prefix_without_verified_odps_code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("Invalid project: ambiguous")}, want: false},
		{name: "member_absence_is_not_parent_absence", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("RAM user does not exist")}, want: false},
		{name: "member_not_found_text_is_not_parent_absence", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("MemberNotFound")}, want: false},
		{name: "authorization_error", err: &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("Invalid project")}, want: false},
		{name: "authorization_not_found_text_is_not_absence", err: &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("NotFound")}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isMaxComputeRoleUserAttachmentParentGoneError(tc.err); got != tc.want {
				t.Fatalf("isMaxComputeRoleUserAttachmentParentGoneError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// Test MaxCompute RoleUserAttachment. <<< Resource test cases, automatically generated.
