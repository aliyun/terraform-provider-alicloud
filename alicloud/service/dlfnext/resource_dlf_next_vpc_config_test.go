package dlfnext_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/dlfnext"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudDlfNextVpcConfig_basic(t *testing.T) {
	vpcName := fmt.Sprintf("tf-testAccDlfVpcConfig%d", tfacctest.RandIntRange(1000, 9999))
	resourceId := "alicloud_dlf_next_vpc_config.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextVpcConfigDestroy,
		Steps: []resource.TestStep{
			{
				// Create without extended options: the entry exists with no
				// options.
				Config: testAccDlfNextVpcConfigConfig(vpcName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextVpcConfigExists(resourceId),
					testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId, nil),
					testAccAlicloudDlfNextVpcConfigRemoteCreatedAtKnown(resourceId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccDlfNextVpcConfigConfig(vpcName, `  extended_options = {
    key1 = "value1"
  }`),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextVpcConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "extended_options.key1", "value1"),
					testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId, map[string]string{"key1": "value1"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// UpdateVpcConfig replaces the options wholesale: key1 is
				// dropped because the new map does not list it.
				Config: testAccDlfNextVpcConfigConfig(vpcName, `  extended_options = {
    key2 = "value2"
  }`),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextVpcConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "extended_options.key2", "value2"),
					resource.TestCheckNoResourceAttr(resourceId, "extended_options.key1"),
					testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId, map[string]string{"key2": "value2"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// An explicit empty map clears every key: the state must stay
				// an empty map (not flip to null), otherwise apply fails with
				// "Provider produced inconsistent result after apply".
				Config: testAccDlfNextVpcConfigConfig(vpcName, `  extended_options = {}`),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextVpcConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "extended_options.%", "0"),
					testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId, map[string]string{}),
				),
			},
			{
				// Import cannot recover the user's explicit-empty intent: the
				// imported state legitimately reads the entry back with the
				// attribute omitted.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "extended_options"},
			},
			{
				// Restore key2 after the explicit-empty round trip in its own
				// step: a data source without a reference to the resource is
				// read during the plan phase, before the same apply updates
				// the resource, so combining the update and the data source
				// check in one step would read the pre-update remote.
				Config: testAccDlfNextVpcConfigConfig(vpcName, `  extended_options = {
    key2 = "value2"
  }`),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextVpcConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "extended_options.key2", "value2"),
					resource.TestCheckNoResourceAttr(resourceId, "extended_options.key1"),
					testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId, map[string]string{"key2": "value2"}),
				),
			},
			{
				Config: testAccDlfNextVpcConfigWithDataSourceConfig(vpcName, `  extended_options = {
    key2 = "value2"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_vpc_configs.default", "vpc_configs.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_dlf_next_vpc_configs.default", "vpc_configs.0.vpc_id", "alicloud_vpc.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_vpc_configs.default", "vpc_configs.0.extended_options.key2", "value2"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_vpc_configs.default", "ids.#", "1"),
				),
			},
		},
	})
}

// TestUnitDlfNextVpcConfigVpcIdValidation keeps the client-side vpc_id format
// check honest without a backend.
func TestUnitDlfNextVpcConfigVpcIdValidation(t *testing.T) {
	schemaResp := fwresource.SchemaResponse{}
	dlfnext.NewVpcConfigResource().Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	attribute, ok := schemaResp.Schema.Attributes["vpc_id"].(schema.StringAttribute)
	if !ok {
		t.Fatal("vpc_id must be a string attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("vpc_id must reject formats the API does not accept")
	}

	for _, tc := range []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{name: "omitted", value: types.StringNull()},
		{name: "unknown computed value", value: types.StringUnknown()},
		{name: "well formed", value: types.StringValue("vpc-bp1abc123")},
		{name: "uppercase rejected", value: types.StringValue("vpc-BP1ABC"), wantError: true},
		{name: "missing prefix rejected", value: types.StringValue("bp1abc123"), wantError: true},
		{name: "empty rejected", value: types.StringValue("vpc-"), wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hasError := false
			for _, attributeValidator := range attribute.Validators {
				validatorResp := validator.StringResponse{}
				attributeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("vpc_id"),
					ConfigValue: tc.value,
				}, &validatorResp)
				hasError = hasError || validatorResp.Diagnostics.HasError()
			}
			if hasError != tc.wantError {
				t.Fatalf("vpc_id validation error = %v, want %v", hasError, tc.wantError)
			}
		})
	}
}

func testAccAlicloudDlfNextVpcConfigExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no DlfNext VpcConfig ID is set")
		}
		return testAccDlfNextVpcConfigRemoteMatches(rs.Primary.ID)
	}
}

// testAccDlfNextVpcConfigRemoteMatches re-reads the entry by the state id
// through the real GetVpcConfig API.
func testAccDlfNextVpcConfigRemoteMatches(id string) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	entry, err := dlfnext.FindVpcConfigEntry(context.Background(), client, id)
	if err != nil {
		return fmt.Errorf("listing the trusted VPCs: %s", err)
	}
	if entry == nil {
		return fmt.Errorf("DlfNext VpcConfig %s does not exist (real GetVpcConfig)", id)
	}
	return nil
}

// testAccAlicloudDlfNextVpcConfigRemoteOptions compares the remote options of
// the state entry against the expected map (nil means "no options").
func testAccAlicloudDlfNextVpcConfigRemoteOptions(resourceId string, want map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		entry, err := dlfnext.FindVpcConfigEntry(context.Background(), client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("listing the trusted VPCs: %s", err)
		}
		var got map[string]string
		if entry != nil {
			got = entry.ExtendedOptions
		}
		if !vpcConfigOptionsEqualForTest(want, got) {
			return fmt.Errorf("remote extendedOptions = %v, want %v (real GetVpcConfig)", got, want)
		}
		return nil
	}
}

// testAccAlicloudDlfNextVpcConfigRemoteCreatedAtKnown asserts the entry carries
// a createdAt timestamp; its exact value changes on every options update.
func testAccAlicloudDlfNextVpcConfigRemoteCreatedAtKnown(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		entry, err := dlfnext.FindVpcConfigEntry(context.Background(), client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("listing the trusted VPCs: %s", err)
		}
		if entry == nil {
			return fmt.Errorf("DlfNext VpcConfig %s does not exist (real GetVpcConfig)", rs.Primary.ID)
		}
		if entry.CreatedAt == "" {
			return fmt.Errorf("DlfNext VpcConfig %s has no createdAt (real GetVpcConfig)", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckAlicloudDlfNextVpcConfigDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_dlf_next_vpc_config" {
			continue
		}
		entry, err := dlfnext.FindVpcConfigEntry(context.Background(), client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("checking DlfNext VpcConfig destroy: %s", err)
		}
		if entry != nil {
			return fmt.Errorf("DlfNext VpcConfig still exists: %s", rs.Primary.ID)
		}
	}
	return nil
}

func vpcConfigOptionsEqualForTest(want, got map[string]string) bool {
	if len(want) != len(got) {
		return false
	}
	for key, value := range want {
		gotValue, exists := got[key]
		if !exists || gotValue != value {
			return false
		}
	}
	return true
}

func testAccDlfNextVpcConfigConfig(vpcName string, optionsBlock string) string {
	return fmt.Sprintf(`
resource "alicloud_vpc" "default" {
  vpc_name   = %q
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_dlf_next_vpc_config" "default" {
  vpc_id = alicloud_vpc.default.id
%s
}`, vpcName, optionsBlock)
}

func testAccDlfNextVpcConfigWithDataSourceConfig(vpcName string, optionsBlock string) string {
	return testAccDlfNextVpcConfigConfig(vpcName, optionsBlock) + fmt.Sprintf(`
data "alicloud_dlf_next_vpc_configs" "default" {
  ids = [alicloud_dlf_next_vpc_config.default.vpc_id]
}
`)
}
