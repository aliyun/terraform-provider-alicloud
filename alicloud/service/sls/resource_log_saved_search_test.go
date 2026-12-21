package sls_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudLogSavedSearch_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_log_saved_search.default"
	// SLS saved search names only accept lowercase characters, and project
	// names are globally unique, so both are randomized per test run.
	savedSearchName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))
	projectName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudLogSavedSearchDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLogSavedSearchBasicConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "name", savedSearchName),
					resource.TestCheckResourceAttr(resourceId, "logstore", "tf-testacc-store"),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 200"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display"),
					resource.TestCheckResourceAttr(resourceId, "topic", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLogSavedSearchTopicConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 500 | select count(*) as cnt"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display-updated"),
					resource.TestCheckResourceAttr(resourceId, "topic", "tf-topic"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLogSavedSearchBasicConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 200"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display"),
					resource.TestCheckResourceAttr(resourceId, "topic", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A second saved search with the same project and name must be
				// rejected with an import hint instead of adopting the
				// existing object.
				Config:      testAccLogSavedSearchDuplicateConfig(projectName, savedSearchName),
				ExpectError: regexp.MustCompile("already exists; run `terraform import"),
			},
			{
				// The rejected duplicate must not alter the existing object or
				// leave a duplicate entry in state.
				Config: testAccLogSavedSearchBasicConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					testAccAlicloudLogSavedSearchDuplicateAbsent(),
					resource.TestCheckResourceAttr(resourceId, "name", savedSearchName),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 200"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display"),
					resource.TestCheckResourceAttr(resourceId, "topic", ""),
				),
			},
		},
	})
}

// TestAccAliCloudLogSavedSearch_complete configures every writable attribute
// at creation (including a non-empty topic), updates them in place, and
// replaces the resource through the ForceNew name argument.
func TestAccAliCloudLogSavedSearch_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_log_saved_search.default"
	savedSearchName := fmt.Sprintf("tf-testacc-savedsearch-complete-%d", tfacctest.RandIntRange(1000000, 9999999))
	projectName := fmt.Sprintf("tf-testacc-savedsearch-complete-%d", tfacctest.RandIntRange(1000000, 9999999))
	renamedSavedSearchName := savedSearchName + "-renamed"
	var savedSearchId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudLogSavedSearchDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLogSavedSearchCompleteConfig(projectName, savedSearchName, "tf-topic-initial", "tf-testacc-display-initial", "* and Status: 200", "alicloud_log_store.default.name"),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					testAccAlicloudLogSavedSearchCaptureId(resourceId, &savedSearchId),
					resource.TestCheckResourceAttr(resourceId, "name", savedSearchName),
					resource.TestCheckResourceAttr(resourceId, "logstore", "tf-testacc-store"),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 200"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display-initial"),
					resource.TestCheckResourceAttr(resourceId, "topic", "tf-topic-initial"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLogSavedSearchCompleteConfig(projectName, savedSearchName, "tf-topic-updated", "tf-testacc-display-updated", "* and Status: 500 | select count(*) as cnt", "alicloud_log_store.updated.name"),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					testAccAlicloudLogSavedSearchIdUnchanged(resourceId, &savedSearchId),
					testAccAlicloudLogSavedSearchRemoteLogstore(&v, "tf-testacc-store-updated"),
					resource.TestCheckResourceAttr(resourceId, "name", savedSearchName),
					resource.TestCheckResourceAttr(resourceId, "logstore", "tf-testacc-store-updated"),
					resource.TestCheckResourceAttr(resourceId, "search_query", "* and Status: 500 | select count(*) as cnt"),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display-updated"),
					resource.TestCheckResourceAttr(resourceId, "topic", "tf-topic-updated"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLogSavedSearchCompleteConfig(projectName, renamedSavedSearchName, "tf-topic-renamed", "tf-testacc-display-renamed", "* and Status: 200", "alicloud_log_store.updated.name"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudLogSavedSearchExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "name", renamedSavedSearchName),
					resource.TestCheckResourceAttr(resourceId, "display_name", "tf-testacc-display-renamed"),
					resource.TestCheckResourceAttr(resourceId, "topic", "tf-topic-renamed"),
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

func testAccAlicloudLogSavedSearchExists(resourceId string, v *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("No SLS Saved Search ID is set")
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		object, err := sls.NewService(client).DescribeLogSavedSearch(context.Background(), rs.Primary.ID, time.Minute)
		if err != nil {
			return fmt.Errorf("Error describing SLS Saved Search: %s", err)
		}
		*v = object
		return nil
	}
}

func testAccAlicloudLogSavedSearchCaptureId(resourceId string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("SLS Saved Search %s has no ID to capture", resourceId)
		}
		*captured = rs.Primary.ID
		return nil
	}
}

func testAccAlicloudLogSavedSearchIdUnchanged(resourceId string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *captured == "" {
			return fmt.Errorf("no SLS Saved Search ID was captured before the logstore update")
		}
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("SLS Saved Search %s is missing from state", resourceId)
		}
		if rs.Primary.ID != *captured {
			return fmt.Errorf("SLS Saved Search ID changed from %q to %q during the logstore update", *captured, rs.Primary.ID)
		}
		return nil
	}
}

func testAccAlicloudLogSavedSearchRemoteLogstore(v *map[string]interface{}, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *v == nil {
			return fmt.Errorf("SLS Saved Search remote object was not captured")
		}
		actual, _ := (*v)["logstore"].(string)
		if actual != expected {
			return fmt.Errorf("SLS Saved Search remote logstore is %q, want %q", actual, expected)
		}
		return nil
	}
}

func testAccAlicloudLogSavedSearchDuplicateAbsent() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for name := range s.RootModule().Resources {
			if name == "alicloud_log_saved_search.duplicate" {
				return fmt.Errorf("rejected duplicate saved search was persisted in state: %s", name)
			}
		}
		return nil
	}
}

func testAccCheckAlicloudLogSavedSearchDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := sls.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_log_saved_search" {
			continue
		}
		_, err := service.DescribeLogSavedSearch(context.Background(), rs.Primary.ID, time.Minute)
		if err != nil {
			if sls.IsLogSavedSearchNotFoundError(err) {
				continue
			}
			return fmt.Errorf("Error checking SLS Saved Search destroy: %s", err)
		}
		return fmt.Errorf("SLS Saved Search still exists: %s", rs.Primary.ID)
	}
	return nil
}

func testAccLogSavedSearchBasicConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}
`, name, project)
}

func testAccLogSavedSearchTopicConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 500 | select count(*) as cnt"
  display_name = "tf-testacc-display-updated"
  topic        = "tf-topic"
}
`, name, project)
}

func testAccLogSavedSearchDuplicateConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

resource "alicloud_log_saved_search" "duplicate" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-duplicate"
}
`, name, project)
}

func testAccLogSavedSearchCompleteConfig(project, name, topic, displayName, searchQuery, logstore string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_store" "updated" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store-updated"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = %s
  search_query = "%s"
  display_name = "%s"
  topic        = "%s"
}
`, name, project, logstore, searchQuery, displayName, topic)
}

func TestUnitLogSavedSearchNameValidation(t *testing.T) {
	res := sls.NewLogSavedSearchResource()
	schemer, ok := res.(interface {
		Schema(context.Context, fwresource.SchemaRequest, *fwresource.SchemaResponse)
	})
	if !ok {
		t.Fatal("saved search resource does not expose Schema")
	}
	schemaResp := &fwresource.SchemaResponse{}
	schemer.Schema(context.Background(), fwresource.SchemaRequest{}, schemaResp)
	nameAttr, ok := schemaResp.Schema.Attributes["name"].(schema.StringAttribute)
	if !ok {
		t.Fatal("name attribute is not a framework string attribute")
	}
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "short ascii", value: "ab", wantErr: true},
		{name: "minimum characters", value: "abc", wantErr: false},
		{name: "two multibyte characters are below minimum characters", value: "测试", wantErr: true},
		{name: "three multibyte characters meet minimum characters", value: "快速查", wantErr: false},
		{name: "twenty four multibyte characters are within character limit", value: "快速查询快速查询快速查询快速查询快速查询快速查询", wantErr: false},
		{name: "63 ascii characters", value: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijk", wantErr: false},
		{name: "64 ascii characters", value: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijkl", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			for _, v := range nameAttr.Validators {
				v.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("name"),
					ConfigValue: types.StringValue(tc.value),
				}, resp)
			}
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("validator diagnostics hasError=%v, want %v: %v", resp.Diagnostics.HasError(), tc.wantErr, resp.Diagnostics)
			}
		})
	}
}
