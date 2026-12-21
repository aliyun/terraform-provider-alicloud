package hbr_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/hashicorp/go-cty/cty"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Hbr CrossAccount. >>> Resource test cases, automatically generated.
// Case CrossAccount验证 9417
func TestAccAliCloudHbrCrossAccount_basic9417(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_cross_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrCrossAccountMap9417)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrCrossAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrcrossaccount%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrCrossAccountBasicDependence9417)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-guangzhou"})
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"cross_account_type":      "CROSS_ACCOUNT",
					"cross_account_user_id":   "${data.alicloud_resource_manager_accounts.default.accounts[0].id}",
					"cross_account_role_name": "${var.name}",
					"alias":                   "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cross_account_type":      "CROSS_ACCOUNT",
						"cross_account_user_id":   acctest.CHECKSET,
						"cross_account_role_name": name,
						"alias":                   name,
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

var AlicloudHbrCrossAccountMap9417 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrCrossAccountBasicDependence9417(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_accounts" "default" {}

`, name)
}

// Test Hbr CrossAccount. <<< Resource test cases, automatically generated.

func TestUnitHbrCrossAccountTypeSchema(t *testing.T) {
	resourceSchema := hbr.ResourceCrossAccount().Schema["cross_account_type"]
	for _, value := range []string{"CROSS_ACCOUNT", "CROSS_ACCOUNT_BY_RD"} {
		if _, errors := resourceSchema.ValidateFunc(value, "cross_account_type"); len(errors) > 0 {
			t.Fatalf("expected %q to be accepted: %v", value, errors)
		}
	}
	if _, errors := resourceSchema.ValidateFunc("SELF_ACCOUNT", "cross_account_type"); len(errors) == 0 {
		t.Fatal("SELF_ACCOUNT must remain unsupported by the public AddCrossAccount contract")
	}
	roleSchema := hbr.ResourceCrossAccount().Schema["cross_account_role_name"]
	if !roleSchema.Optional || !roleSchema.Computed || roleSchema.Required {
		t.Fatalf("role must be conditionally optional and readable: %#v", roleSchema)
	}
}

func TestUnitHbrCrossAccountCustomizeDiffUsesRawConfig(t *testing.T) {
	for _, test := range []struct {
		name      string
		roleName  cty.Value
		wantError bool
	}{
		{name: "computed role retained in state is not user input", roleName: cty.NullVal(cty.String)},
		{name: "explicit role is rejected", roleName: cty.StringVal("role-a"), wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resourceDefinition := hbr.ResourceCrossAccount()
			data := sdkschema.TestResourceDataRaw(t, resourceDefinition.Schema, map[string]interface{}{
				"cross_account_type":      "CROSS_ACCOUNT_BY_RD",
				"cross_account_user_id":   123,
				"cross_account_role_name": "role-from-read",
			})
			data.SetId("123:")
			state := data.State()
			state.RawConfig = cty.ObjectVal(map[string]cty.Value{
				"cross_account_type":      cty.StringVal("CROSS_ACCOUNT_BY_RD"),
				"cross_account_user_id":   cty.StringVal("123"),
				"cross_account_role_name": test.roleName,
				"alias":                   cty.NullVal(cty.String),
			})
			_, err := resourceDefinition.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"cross_account_type":    "CROSS_ACCOUNT_BY_RD",
				"cross_account_user_id": 123,
			}), nil)
			if (err != nil) != test.wantError {
				t.Fatalf("CustomizeDiff error = %v, wantError = %v", err, test.wantError)
			}
		})
	}
}

func TestUnitHbrCrossAccountCustomizeDiffUsesComputedType(t *testing.T) {
	for _, test := range []struct {
		name      string
		typeValue string
		roleName  string
		alias     string
		id        string
	}{
		{name: "imported resource-directory relationship", typeValue: "CROSS_ACCOUNT_BY_RD", alias: "dynamic-member-name", id: "123:"},
		{name: "existing role-based relationship", typeValue: "CROSS_ACCOUNT", roleName: "role-a", alias: "alias-a", id: "123:role-a"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resourceDefinition := hbr.ResourceCrossAccount()
			data := sdkschema.TestResourceDataRaw(t, resourceDefinition.Schema, map[string]interface{}{
				"cross_account_type":      test.typeValue,
				"cross_account_user_id":   123,
				"cross_account_role_name": test.roleName,
				"alias":                   test.alias,
			})
			data.SetId(test.id)
			state := data.State()
			state.RawState = cty.ObjectVal(map[string]cty.Value{
				"cross_account_type":      cty.StringVal(test.typeValue),
				"cross_account_user_id":   cty.StringVal("123"),
				"cross_account_role_name": cty.StringVal(test.roleName),
				"alias":                   cty.StringVal(test.alias),
			})
			state.RawConfig = cty.ObjectVal(map[string]cty.Value{
				"cross_account_type":      cty.NullVal(cty.String),
				"cross_account_user_id":   cty.StringVal("123"),
				"cross_account_role_name": cty.NullVal(cty.String),
				"alias":                   cty.NullVal(cty.String),
			})
			_, err := resourceDefinition.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"cross_account_user_id": 123,
			}), nil)
			if err != nil {
				t.Fatalf("CustomizeDiff with omitted cross_account_type: %v", err)
			}
		})
	}
}

func TestUnitHbrCrossAccountCustomizeDiffRequiresAlias(t *testing.T) {
	resourceDefinition := hbr.ResourceCrossAccount()
	data := sdkschema.TestResourceDataRaw(t, resourceDefinition.Schema, map[string]interface{}{
		"cross_account_type":      "CROSS_ACCOUNT",
		"cross_account_user_id":   123,
		"cross_account_role_name": "role-a",
	})
	data.SetId("123:role-a")
	state := data.State()
	state.RawConfig = cty.ObjectVal(map[string]cty.Value{
		"cross_account_type":      cty.StringVal("CROSS_ACCOUNT"),
		"cross_account_user_id":   cty.StringVal("123"),
		"cross_account_role_name": cty.StringVal("role-a"),
		"alias":                   cty.NullVal(cty.String),
	})
	_, err := resourceDefinition.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"cross_account_type":      "CROSS_ACCOUNT",
		"cross_account_user_id":   123,
		"cross_account_role_name": "role-a",
	}), nil)
	if err == nil || err.Error() != "alias is required when cross_account_type is CROSS_ACCOUNT" {
		t.Fatalf("CustomizeDiff error = %v, want alias-required error", err)
	}
}

func TestUnitHbrCrossAccountDescribePagination(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		for key, want := range map[string]string{"Action": "DescribeCrossAccounts", "PageSize": "99"} {
			if got := r.Form.Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		switch r.Form.Get("PageNumber") {
		case "1":
			items := make([]map[string]interface{}, 0, 99)
			for index := 0; index < 99; index++ {
				items = append(items, map[string]interface{}{
					"CrossAccountUserId": 5732996276414779, "CrossAccountRoleName": fmt.Sprintf("other-%d", index), "CrossAccountType": "CROSS_ACCOUNT",
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"CrossAccounts": map[string]interface{}{"CrossAccount": items}, "TotalCount": 100,
			})
		case "2":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"CrossAccounts": map[string]interface{}{"CrossAccount": []map[string]interface{}{
					{"CrossAccountUserId": 5732996276414779, "CrossAccountRoleName": "", "CrossAccountType": "CROSS_ACCOUNT_BY_RD"},
					{"CrossAccountUserId": 5732996276414779, "CrossAccountRoleName": "role-a", "CrossAccountType": "CROSS_ACCOUNT"},
				}},
			})
		default:
			t.Errorf("unexpected PageNumber %q", r.Form.Get("PageNumber"))
		}
	})
	service := hbr.NewHbrServiceV2(client)
	resourceDirectory, err := service.DescribeHbrCrossAccount("5732996276414779:")
	if err != nil {
		t.Fatalf("resource-directory lookup: %v", err)
	}
	if got := resourceDirectory["CrossAccountType"]; got != "CROSS_ACCOUNT_BY_RD" {
		t.Fatalf("CrossAccountType = %v", got)
	}
	roleBased, err := service.DescribeHbrCrossAccount("5732996276414779:role-a")
	if err != nil {
		t.Fatalf("role-based lookup: %v", err)
	}
	if got := roleBased["CrossAccountRoleName"]; got != "role-a" {
		t.Fatalf("CrossAccountRoleName = %v", got)
	}
}

func TestUnitHbrCrossAccountDescribeUsesTotalCount(t *testing.T) {
	t.Run("full final page does not request an empty page", func(t *testing.T) {
		requests := 0
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			items := make([]map[string]interface{}, 0, 99)
			for index := 0; index < 99; index++ {
				items = append(items, map[string]interface{}{"CrossAccountUserId": index + 1, "CrossAccountType": "CROSS_ACCOUNT"})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"CrossAccounts": map[string]interface{}{"CrossAccount": items}, "TotalCount": 99})
		})
		_, err := hbr.NewHbrServiceV2(client).DescribeHbrCrossAccount("5732996276414779:")
		if err == nil {
			t.Fatal("expected NotFound when the target is absent from the final page")
		}
		if requests != 1 {
			t.Fatalf("requests = %d, want exactly one final page", requests)
		}
	})

	t.Run("short non-final page continues to the target", func(t *testing.T) {
		requests := 0
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request: %v", err)
			}
			requests++
			if r.Form.Get("PageNumber") == "1" {
				items := make([]map[string]interface{}, 0, 50)
				for index := 0; index < 50; index++ {
					items = append(items, map[string]interface{}{"CrossAccountUserId": index + 1, "CrossAccountType": "CROSS_ACCOUNT"})
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"CrossAccounts": map[string]interface{}{"CrossAccount": items}, "TotalCount": 51})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"CrossAccounts": map[string]interface{}{"CrossAccount": []map[string]interface{}{{"CrossAccountUserId": 5732996276414779, "CrossAccountType": "CROSS_ACCOUNT_BY_RD"}}},
				"TotalCount":    51,
			})
		})
		object, err := hbr.NewHbrServiceV2(client).DescribeHbrCrossAccount("5732996276414779:")
		if err != nil {
			t.Fatalf("short-page lookup: %v", err)
		}
		if object["CrossAccountType"] != "CROSS_ACCOUNT_BY_RD" || requests != 2 {
			t.Fatalf("object = %#v, requests = %d", object, requests)
		}
	})
}

func TestUnitHbrCrossAccountDescribeLargeUIDPrecision(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"CrossAccounts": map[string]interface{}{"CrossAccount": []map[string]interface{}{
				{"CrossAccountUserId": 9007199254740993, "CrossAccountRoleName": "", "CrossAccountType": "CROSS_ACCOUNT_BY_RD"},
			}},
		})
	})
	service := hbr.NewHbrServiceV2(client)
	object, err := service.DescribeHbrCrossAccount("9007199254740993:")
	if err != nil {
		t.Fatalf("large UID lookup: %v", err)
	}
	if got := fmt.Sprint(object["CrossAccountUserId"]); got != "9007199254740993" {
		t.Fatalf("CrossAccountUserId = %s, want exact int64", got)
	}
}

func TestUnitHbrCrossAccountReadResourceDirectoryClearsAlias(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"CrossAccounts": map[string]interface{}{"CrossAccount": []map[string]interface{}{
				{
					"CrossAccountUserId":   5732996276414779,
					"CrossAccountRoleName": "",
					"CrossAccountType":     "CROSS_ACCOUNT_BY_RD",
					"Alias":                "dynamic-member-display-name",
					"CreatedTime":          1797564621,
				},
			}},
		})
	})
	data := sdkschema.TestResourceDataRaw(t, hbr.ResourceCrossAccount().Schema, map[string]interface{}{
		"cross_account_type":    "CROSS_ACCOUNT_BY_RD",
		"cross_account_user_id": 5732996276414779,
	})
	data.SetId("5732996276414779:")
	if err := hbr.ResourceCrossAccountRead(data, client); err != nil {
		t.Fatalf("ResourceCrossAccountRead: %v", err)
	}
	if got := data.Get("alias"); got != "" {
		t.Fatalf("alias = %q, want empty for resource-directory mode", got)
	}
	if got := data.Get("cross_account_role_name"); got != "" {
		t.Fatalf("cross_account_role_name = %q, want empty", got)
	}
}

func TestUnitHbrCrossAccountDeleteLegacyStateOmitsType(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("CrossAccountType"); got != "" {
			t.Errorf("CrossAccountType = %q, want omitted for legacy state", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "200", "Success": true})
	})
	data := sdkschema.TestResourceDataRaw(t, hbr.ResourceCrossAccount().Schema, map[string]interface{}{
		"cross_account_user_id": 123,
	})
	data.SetId("123:")
	if err := hbr.ResourceCrossAccountDelete(data, client); err != nil {
		t.Fatalf("ResourceCrossAccountDelete: %v", err)
	}
}

func TestAccAliCloudHbrCrossAccount_resourceDirectory(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_cross_account.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrCrossAccount")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-guangzhou"})
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrCrossAccountResourceDirectoryDependence + `
resource "alicloud_hbr_cross_account" "default" {
  cross_account_type    = "CROSS_ACCOUNT"
  cross_account_user_id = terraform_data.member_account.output
}
`,
				ExpectError: regexp.MustCompile("cross_account_role_name is required when cross_account_type is CROSS_ACCOUNT"),
			},
			{
				Config: testAccHbrCrossAccountResourceDirectoryDependence + `
resource "alicloud_hbr_cross_account" "default" {
  cross_account_type      = "CROSS_ACCOUNT"
  cross_account_user_id   = terraform_data.member_account.output
  cross_account_role_name = "role-a"
}
`,
				ExpectError: regexp.MustCompile("alias is required when cross_account_type is CROSS_ACCOUNT"),
			},
			{
				Config: testAccHbrCrossAccountResourceDirectoryDependence + `
resource "alicloud_hbr_cross_account" "default" {
  cross_account_type    = "CROSS_ACCOUNT_BY_RD"
  cross_account_user_id = terraform_data.member_account.output
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cross_account_type", "CROSS_ACCOUNT_BY_RD"),
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(":$")),
					resource.TestCheckResourceAttrSet(resourceId, "cross_account_user_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
				),
			},
			{
				Config: testAccHbrCrossAccountResourceDirectoryDependence + `
resource "alicloud_hbr_cross_account" "default" {
  cross_account_type    = "CROSS_ACCOUNT_BY_RD"
  cross_account_user_id = terraform_data.member_account.output
}
`,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccHbrCrossAccountResourceDirectoryDependence = `
variable "member_account_id" {
  type    = string
  default = null
}

data "alicloud_resource_manager_accounts" "default" {}

locals {
  healthy_members = [
    for item in data.alicloud_resource_manager_accounts.default.accounts : item
    if contains(["CreateSuccess", "InviteSuccess", "PromoteSuccess"], item.status) &&
    try(item.deletion_status, "") != "Deleting" &&
    (var.member_account_id == null || item.id == var.member_account_id)
  ]
}

resource "terraform_data" "member_account" {
  input = try(local.healthy_members[0].id, "")
  lifecycle {
    precondition {
      condition     = length(local.healthy_members) > 0
      error_message = "A healthy resource-directory member account is required; set member_account_id to override the automatic selection."
    }
  }
}
`
